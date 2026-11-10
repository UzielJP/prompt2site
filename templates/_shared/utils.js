/* Utilidades compartidas para los templates de prompt2site */
(function (global) {
  'use strict';

  function escapeHtml(str) {
    if (str === null || str === undefined) return '';
    return String(str)
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;')
      .replace(/"/g, '&quot;')
      .replace(/'/g, '&#39;');
  }

  function formatBytes(bytes) {
    var b = Number(bytes);
    if (!b || b <= 0) return '';
    var units = ['B', 'KB', 'MB', 'GB', 'TB'];
    var i = 0;
    while (b >= 1024 && i < units.length - 1) {
      b /= 1024;
      i++;
    }
    return (i === 0 ? b : b.toFixed(1)) + ' ' + units[i];
  }

  function applyTheme(theme) {
    var root = document.documentElement;
    if (theme === 'dark' || theme === 'light') {
      root.setAttribute('data-theme', theme);
    } else {
      root.removeAttribute('data-theme');
    }
    var btn = document.getElementById('theme-toggle');
    if (btn) {
      var isDark = root.getAttribute('data-theme') === 'dark' ||
        (!root.getAttribute('data-theme') && window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches);
      btn.textContent = isDark ? '☀️ Claro' : '🌙 Oscuro';
      btn.setAttribute('aria-label', isDark ? 'Cambiar a modo claro' : 'Cambiar a modo oscuro');
    }
  }

  function initTheme(defaultTheme) {
    var saved = null;
    try {
      saved = localStorage.getItem('prompt2site-theme');
    } catch (_) {}
    var initial = saved || defaultTheme || 'auto';
    applyTheme(initial);

    var btn = document.getElementById('theme-toggle');
    if (btn) {
      btn.addEventListener('click', function () {
        var root = document.documentElement;
        var current = root.getAttribute('data-theme');
        var isDark = current === 'dark' ||
          (!current && window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches);
        var next = isDark ? 'light' : 'dark';
        try {
          localStorage.setItem('prompt2site-theme', next);
        } catch (_) {}
        applyTheme(next);
      });
    }
  }

  async function loadContent() {
    var res = await fetch('./content.json', { cache: 'no-cache' });
    if (!res.ok) {
      throw new Error('No se pudo cargar content.json (HTTP ' + res.status + ')');
    }
    var data = await res.json();
    if (data.title) {
      document.title = data.title;
      var titleEl = document.getElementById('site-title');
      if (titleEl) titleEl.textContent = data.title;
    }
    var descEl = document.getElementById('site-description');
    if (descEl) {
      descEl.textContent = data.description || '';
      descEl.style.display = data.description ? '' : 'none';
    }
    initTheme(data.theme || 'auto');
    return data;
  }

  // Parser mínimo de Markdown a HTML seguro (sin dependencias externas).
  function parseMarkdown(md) {
    if (!md) return '';
    var lines = String(md).replace(/\r\n/g, '\n').split('\n');
    var html = [];
    var inCode = false;
    var codeBuf = [];
    var listType = null;

    function closeList() {
      if (listType) {
        html.push('</' + listType + '>');
        listType = null;
      }
    }

    function inlineFormat(text) {
      var s = escapeHtml(text);
      // Imágenes ![alt](src)
      s = s.replace(/!\[([^\]]*)\]\(([^)]+)\)/g, '<img src="$2" alt="$1" loading="lazy">');
      // Enlaces [texto](url)
      s = s.replace(/\[([^\]]+)\]\(([^)]+)\)/g, '<a href="$2" target="_blank" rel="noopener noreferrer">$1</a>');
      // Código inline `code`
      s = s.replace(/`([^`]+)`/g, '<code>$1</code>');
      // Negrita **texto**
      s = s.replace(/\*\*([^*]+)\*\*/g, '<strong>$1</strong>');
      // Cursiva *texto*
      s = s.replace(/\*([^*]+)\*/g, '<em>$1</em>');
      return s;
    }

    for (var i = 0; i < lines.length; i++) {
      var line = lines[i];
      if (line.trim().indexOf('```') === 0) {
        closeList();
        if (!inCode) {
          inCode = true;
          codeBuf = [];
        } else {
          html.push('<pre><code>' + escapeHtml(codeBuf.join('\n')) + '</code></pre>');
          inCode = false;
        }
        continue;
      }
      if (inCode) {
        codeBuf.push(line);
        continue;
      }

      var trimmed = line.trim();
      if (!trimmed) {
        closeList();
        continue;
      }

      var hMatch = trimmed.match(/^(#{1,6})\s+(.*)$/);
      if (hMatch) {
        closeList();
        var level = hMatch[1].length;
        html.push('<h' + level + '>' + inlineFormat(hMatch[2]) + '</h' + level + '>');
        continue;
      }

      if (/^---+$/.test(trimmed) || /^\*\*\*+$/.test(trimmed)) {
        closeList();
        html.push('<hr>');
        continue;
      }

      var ulMatch = trimmed.match(/^[-*+]\s+(.*)$/);
      if (ulMatch) {
        if (listType !== 'ul') {
          closeList();
          listType = 'ul';
          html.push('<ul>');
        }
        html.push('<li>' + inlineFormat(ulMatch[1]) + '</li>');
        continue;
      }

      var olMatch = trimmed.match(/^\d+\.\s+(.*)$/);
      if (olMatch) {
        if (listType !== 'ol') {
          closeList();
          listType = 'ol';
          html.push('<ol>');
        }
        html.push('<li>' + inlineFormat(olMatch[1]) + '</li>');
        continue;
      }

      var bqMatch = trimmed.match(/^>\s?(.*)$/);
      if (bqMatch) {
        closeList();
        html.push('<blockquote>' + inlineFormat(bqMatch[1]) + '</blockquote>');
        continue;
      }

      closeList();
      html.push('<p>' + inlineFormat(trimmed) + '</p>');
    }

    closeList();
    if (inCode) {
      html.push('<pre><code>' + escapeHtml(codeBuf.join('\n')) + '</code></pre>');
    }
    return html.join('\n');
  }

  global.Prompt2siteUtils = {
    escapeHtml: escapeHtml,
    formatBytes: formatBytes,
    loadContent: loadContent,
    parseMarkdown: parseMarkdown
  };
})(window);
