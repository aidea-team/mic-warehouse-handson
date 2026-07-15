// Phase 12 chat overlay: a warehouse assistant widget on MIC's Articoli page.
// Injected by the strangler facade before app.js, exactly like the Phase 07
// auth overlay: the monolith's code is never touched.
//
// The widget only renders on the articles route (#/articles). It keeps the
// conversation in memory and sends the full history to the chatbot backend
// on every turn; the backend runs the agent whose only capabilities are the
// MCP tools of the Warehouse BC.
(function () {
  'use strict';

  var CHAT_ENDPOINT = '/chatbot/chat';
  var messages = []; // {role, content}

  var root, panel, toggleBtn, bodyEl, inputEl, sendBtn;

  function onArticlesRoute() {
    return (window.location.hash || '').indexOf('articles') !== -1;
  }

  function el(tag, style, text) {
    var node = document.createElement(tag);
    if (style) node.setAttribute('style', style);
    if (text) node.textContent = text;
    return node;
  }

  function build() {
    root = el('div', 'position:fixed; bottom:24px; right:24px; z-index:99999; font-family:Helvetica,Arial,sans-serif;');

    toggleBtn = el('button',
      'width:56px; height:56px; border-radius:50%; border:none; background:#2196F3; color:#fff;' +
      'font-size:13px; font-weight:700; cursor:pointer; box-shadow:0 4px 14px rgba(0,0,0,0.25); letter-spacing:0.5px;',
      'AI');
    toggleBtn.title = 'Warehouse assistant';

    panel = el('div',
      'display:none; position:fixed; bottom:92px; right:24px; width:360px; height:480px; background:#fff;' +
      'border:1px solid #B0BEC5; border-radius:12px; box-shadow:0 8px 30px rgba(0,0,0,0.25);' +
      'flex-direction:column; overflow:hidden;');

    var header = el('div',
      'background:#2196F3; color:#fff; padding:12px 16px; font-size:14px; font-weight:700;',
      'Warehouse assistant');
    var sub = el('div', 'font-size:11px; font-weight:400; opacity:0.9; margin-top:2px;',
      'answers come from the Warehouse BC, through MCP tools');
    header.appendChild(sub);

    bodyEl = el('div', 'flex:1; overflow-y:auto; padding:12px; background:#F7FAFC;');

    var footer = el('div', 'display:flex; gap:8px; padding:10px; border-top:1px solid #E0E0E0; background:#fff;');
    inputEl = el('input',
      'flex:1; border:1px solid #B0BEC5; border-radius:8px; padding:8px 10px; font-size:13px; outline:none;');
    inputEl.placeholder = 'Ask about the warehouse...';
    sendBtn = el('button',
      'border:none; background:#2196F3; color:#fff; border-radius:8px; padding:8px 14px;' +
      'font-size:13px; font-weight:700; cursor:pointer;', 'Send');
    footer.appendChild(inputEl);
    footer.appendChild(sendBtn);

    panel.appendChild(header);
    panel.appendChild(bodyEl);
    panel.appendChild(footer);
    root.appendChild(panel);
    root.appendChild(toggleBtn);
    document.body.appendChild(root);

    toggleBtn.addEventListener('click', function () {
      var open = panel.style.display !== 'none';
      panel.style.display = open ? 'none' : 'flex';
      if (!open) {
        if (messages.length === 0) {
          addBubble('assistant', 'Hi! Ask me about warehouse articles and stock. I can also create articles or adjust quantities.');
        }
        inputEl.focus();
      }
    });
    sendBtn.addEventListener('click', send);
    inputEl.addEventListener('keydown', function (e) { if (e.key === 'Enter') send(); });

    window.addEventListener('hashchange', syncVisibility);
    syncVisibility();
  }

  function syncVisibility() {
    root.style.display = onArticlesRoute() ? 'block' : 'none';
  }

  function addBubble(role, text, tools) {
    var mine = role === 'user';
    var wrap = el('div', 'display:flex; margin:6px 0; justify-content:' + (mine ? 'flex-end' : 'flex-start') + ';');
    var bubble = el('div',
      'max-width:82%; padding:8px 12px; border-radius:12px; font-size:13px; line-height:1.45; white-space:pre-wrap;' +
      (mine
        ? 'background:#2196F3; color:#fff; border-bottom-right-radius:4px;'
        : 'background:#fff; color:#333; border:1px solid #E0E0E0; border-bottom-left-radius:4px;'),
      text);
    wrap.appendChild(bubble);
    bodyEl.appendChild(wrap);
    if (tools && tools.length) {
      var chips = el('div', 'display:flex; gap:6px; flex-wrap:wrap; margin:2px 0 6px 2px;');
      tools.forEach(function (t) {
        chips.appendChild(el('span',
          'font-family:monospace; font-size:10.5px; background:#EBF4FA; color:#1565C0;' +
          'border:1px solid #90CAF9; border-radius:10px; padding:2px 8px;', t));
      });
      bodyEl.appendChild(chips);
    }
    bodyEl.scrollTop = bodyEl.scrollHeight;
    return bubble;
  }

  function send() {
    var text = (inputEl.value || '').trim();
    if (!text) return;
    inputEl.value = '';
    messages.push({ role: 'user', content: text });
    addBubble('user', text);
    var pending = addBubble('assistant', '...');
    sendBtn.disabled = true;

    fetch(CHAT_ENDPOINT, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ messages: messages })
    })
      .then(function (res) {
        if (!res.ok) throw new Error('chatbot backend answered ' + res.status);
        return res.json();
      })
      .then(function (data) {
        pending.parentNode.parentNode.removeChild(pending.parentNode);
        messages.push({ role: 'assistant', content: data.reply });
        addBubble('assistant', data.reply, data.tools_used);
      })
      .catch(function (err) {
        pending.textContent = 'The assistant is unavailable: ' + err.message;
      })
      .finally(function () {
        sendBtn.disabled = false;
        inputEl.focus();
      });
  }

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', build);
  } else {
    build();
  }
})();
