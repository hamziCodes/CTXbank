// CTXbank site: nav, notebook tabs, copy buttons, reveal, Connect page.
(function () {
  'use strict';

  var nav = document.getElementById('nav');
  function thin() { nav.classList.toggle('thin', window.scrollY > window.innerHeight * 0.25); }
  window.addEventListener('scroll', thin, { passive: true });
  thin();

  var PAGES = {
    projectbrief: ['What you\'re building', '# Project brief\n\nA CLI that turns bank CSV\nexports into a clean ledger.'],
    productContext: ['Why it exists', '# Product context\n\nBookkeepers retype statements\nby hand every month.'],
    systemPatterns: ['How the code is shaped', '# Patterns\n\nParsers never write files.\nOne package per bank format.'],
    techContext: ['What it runs on', '# Tech context\n\nGo, standard library only.\nTests: go test ./...'],
    activeContext: ['What you\'re doing now', '## Focus\nFix the date parser\n\n## Next steps\n1. Add a test for leap years'],
    progress: ['What\'s done and what\'s left', '- [x] Read CSV files\n- [/] Parse dates\n- [ ] Export ledger'],
    decisionLog: ['Why you chose it', '## ADR 002\nStore amounts as integer\ncents. Floats lost a penny.']
  };
  var tabs = Array.prototype.slice.call(document.querySelectorAll('[data-file]'));
  tabs.forEach(function (tab, i) {
    tab.addEventListener('click', function () { open(tab); });
    tab.addEventListener('keydown', function (e) {
      var step = /Right|Down/.test(e.key) ? 1 : /Left|Up/.test(e.key) ? -1 : 0;
      if (!step) return;
      e.preventDefault();
      var next = tabs[(i + step + tabs.length) % tabs.length];
      next.focus();
      open(next);
    });
  });
  function open(tab) {
    var file = tab.getAttribute('data-file');
    tabs.forEach(function (t) { t.setAttribute('aria-selected', t === tab ? 'true' : 'false'); });
    document.getElementById('page-file').textContent = file + '.md';
    document.getElementById('page-title').textContent = PAGES[file][0];
    document.getElementById('page-body').textContent = PAGES[file][1];
  }

  var reveals = document.querySelectorAll('.reveal');
  if ('IntersectionObserver' in window) {
    var observer = new IntersectionObserver(function (entries) {
      entries.forEach(function (en) {
        if (en.isIntersecting) { en.target.classList.add('visible'); observer.unobserve(en.target); }
      });
    }, { threshold: 0.05 });
    reveals.forEach(function (el) { observer.observe(el); });
  } else {
    reveals.forEach(function (el) { el.classList.add('visible'); });
  }

  /* ---------- copy buttons ---------- */
  document.querySelectorAll('.copy').forEach(function (btn) {
    btn.addEventListener('click', function () {
      var text = btn.getAttribute('data-copy');
      function done() {
        btn.classList.add('copied');
        var orig = btn.textContent;
        btn.textContent = 'Copied';
        setTimeout(function () { btn.classList.remove('copied'); btn.textContent = orig; }, 1600);
      }
      if (navigator.clipboard && navigator.clipboard.writeText) {
        navigator.clipboard.writeText(text).then(done, done);
      } else {
        var ta = document.createElement('textarea');
        ta.value = text;
        document.body.appendChild(ta);
        ta.select();
        try { document.execCommand('copy'); } catch (e) {}
        document.body.removeChild(ta);
        done();
      }
    });
  });

  /* ---------- Connect page ---------- */
  var tokenInput = document.getElementById('connect-token');
  var portInput = document.getElementById('connect-port');
  var testBtn = document.getElementById('btn-test-connection');
  var openBtn = document.getElementById('btn-open-dashboard');
  var statusBox = document.getElementById('connect-status');
  var lastGoodUrl = null;

  function localUrl() {
    var port = parseInt(portInput.value, 10) || 4242;
    var token = tokenInput.value.trim();
    return 'http://localhost:' + port + '?token=' + encodeURIComponent(token);
  }

  function setStatus(kind, html) {
    statusBox.className = 'connect-status' + (kind ? ' ' + kind : '');
    statusBox.innerHTML = html;
  }

  // Returns a promise resolving true if SOMETHING answers on the port.
  // A no-cors fetch resolves (opaque) even when the server sends no CORS
  // headers — which is exactly what an outdated ctx does. That lets us
  // tell "old version" apart from "nothing running".
  function probeReachable(port, ms) {
    return new Promise(function (resolve) {
      var controller = new AbortController();
      var timer = setTimeout(function () { controller.abort(); resolve(false); }, ms || 2500);
      fetch('http://localhost:' + port + '/api/status', { mode: 'no-cors', signal: controller.signal })
        .then(function () { clearTimeout(timer); resolve(true); })
        .catch(function () { clearTimeout(timer); resolve(false); });
    });
  }

  function testConnection() {
    var token = tokenInput.value.trim();
    if (!token) {
      setStatus('err', 'Paste your project token first — run <code>ctx token</code> in your project to get it.');
      return;
    }
    var port = parseInt(portInput.value, 10) || 4242;
    var url = 'http://localhost:' + port + '/api/status?token=' + encodeURIComponent(token);
    setStatus('', 'Knocking on your local dashboard…');
    openBtn.disabled = true;
    lastGoodUrl = null;

    var controller = new AbortController();
    var timer = setTimeout(function () { controller.abort(); }, 5000);

    fetch(url, { signal: controller.signal, mode: 'cors' })
      .then(function (res) {
        clearTimeout(timer);
        if (res.status === 401) throw new Error('bad-token');
        if (!res.ok) throw new Error('http-' + res.status);
        return res.json();
      })
      .then(function (data) {
        var name = (data && data.project_name) || 'your project';
        var branch = data && data.branch ? ' &middot; <code>' + escapeHtml(data.branch) + '</code>' : '';
        var ver = data && data.ctx_version ? ' &middot; ctx ' + escapeHtml(String(data.ctx_version).replace(/^v?/, 'v')) : '';
        lastGoodUrl = localUrl();
        openBtn.disabled = false;
        setStatus('ok', 'Connected to <strong>' + escapeHtml(name) + '</strong>' + branch + ver + '. Your dashboard is ready.');
      })
      .catch(function (err) {
        clearTimeout(timer);
        if (err && err.message === 'bad-token') {
          setStatus('err', 'That token was rejected. Make sure it matches <code>ctx token</code> output <em>in the same project folder</em> where you ran <code>ctx ui</code> — every project has its own token.');
          return;
        }
        // Network-level failure: is anything even listening?
        setStatus('', 'That didn\'t answer — checking what\'s on that port…');
        probeReachable(port).then(function (reachable) {
          if (reachable) {
            setStatus('err', 'Something is running on port ' + port + ', but it won\'t talk to this page. You\'re almost certainly on an <strong>outdated ctx</strong> (older versions can\'t do this handshake). Update: <code>go install github.com/hamziCodes/CTXbank/cmd/ctx@latest</code> — or re-run the installer — then <code>ctx ui</code> again.');
          } else {
            setStatus('err', 'Can\'t reach your dashboard. Is <code>ctx ui</code> running in your project? It serves on <code>localhost:' + port + '</code>.');
          }
        });
      });
  }

  function escapeHtml(s) {
    return String(s).replace(/[&<>"']/g, function (c) {
      return { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c];
    });
  }

  if (testBtn) testBtn.addEventListener('click', testConnection);
  if (openBtn) openBtn.addEventListener('click', function () {
    if (lastGoodUrl) window.open(lastGoodUrl, '_blank', 'noopener');
  });
  if (tokenInput) {
    // Typing a new token invalidates the previous check.
    tokenInput.addEventListener('input', function () {
      openBtn.disabled = true;
      lastGoodUrl = null;
    });
    tokenInput.addEventListener('keydown', function (e) {
      if (e.key === 'Enter') testConnection();
    });
  }

})();
