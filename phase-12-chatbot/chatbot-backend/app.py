"""Phase 12 chatbot backend: a thin chat API over an OpenAI agent whose only
capabilities are the MCP tools of the Warehouse BC (Phase 11).

POST /chat {"messages": [{"role": "user"|"assistant", "content": "..."}]}
  -> {"reply": "...", "tools_used": ["list_articles", ...]}

The conversation state lives in the browser widget; every request carries the
full history. The agent connects to the MCP server over Streamable HTTP and
discovers the tools at startup: nothing warehouse-specific is coded here.
"""

import os
from contextlib import asynccontextmanager

from agents import Agent, Runner
from agents.mcp import MCPServerStreamableHttp
from fastapi import FastAPI
from pydantic import BaseModel

MCP_URL = os.environ.get("MCP_URL", "http://mcp-server:8090")
MODEL = os.environ.get("OPENAI_MODEL", "gpt-4.1-mini")

INSTRUCTIONS = """You are the warehouse assistant inside MIC, the company's
management application. You answer questions about warehouse articles and
stock, and you can create articles or adjust stock when the user asks.

Rules:
- Use the tools for every factual claim about the warehouse; never invent
  articles, prices, or quantities.
- Prices are stored in euro cents; always show them to the user in euros.
- Creating articles and adjusting stock are permanent writes: do them only
  on an explicit request, and confirm what you did, quoting the article id.
- If a tool denies an action, explain the denial; do not retry.
- Answer in the language the user writes in. Keep answers short: this is a
  chat widget, not a report."""

mcp_server = MCPServerStreamableHttp(
    params={"url": MCP_URL},
    cache_tools_list=True,
    name="warehouse-bc",
)

agent = Agent(
    name="Warehouse Assistant",
    instructions=INSTRUCTIONS,
    model=MODEL,
    mcp_servers=[mcp_server],
)


@asynccontextmanager
async def lifespan(app: FastAPI):
    await mcp_server.connect()
    yield
    await mcp_server.cleanup()


app = FastAPI(lifespan=lifespan)


class ChatMessage(BaseModel):
    role: str
    content: str


class ChatRequest(BaseModel):
    messages: list[ChatMessage]


@app.get("/health")
async def health():
    return {"status": "ok", "model": MODEL, "mcp_url": MCP_URL}


@app.post("/chat")
async def chat(req: ChatRequest):
    conversation = [{"role": m.role, "content": m.content} for m in req.messages]
    result = await Runner.run(agent, input=conversation, max_turns=8)

    tools_used = []
    for item in result.new_items:
        raw = getattr(item, "raw_item", None)
        name = getattr(raw, "name", None)
        if getattr(item, "type", "") == "tool_call_item" and name:
            tools_used.append(name)

    return {"reply": result.final_output, "tools_used": tools_used}
