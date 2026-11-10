(function () {
  'use strict';

  var TYPE_ICONS = {
    image: '🖼️',
    pdf: '📕',
    doc: '📄',
    markdown: '📝',
    audio: '🎵',
    video: '🎬',
    wasm: '🕹️',
    data: '📊',
    other: '📦'
  };

  var TYPE_LABELS = {
    all: 'Todos',
    image: 'Imágenes',
    pdf: 'PDF',
    doc: 'Documentos',
    markdown: 'Markdown',
    audio: 'Audio',
    video: 'Video',
    wasm: 'WASM',
    data: 'Datos',
    other: 'Otros'
  };

  var state = {
    items: [],
    query: '',
    activeType: 'all',
    view: 'grid'
  };

  var container = document.getElementById('items-container');
  var counterEl = document.getElementById('file-counter');
  var searchInput = document.getElementById('search-input');
  var filtersEl = document.getElementById('type-filters');
  var btnGrid = document.getElementById('view-grid');
  var btnList = document.getElementById('view-list');
  var modal = document.getElementById('preview-modal');
  var modalTitle = document.getElementById('preview-title');
  var modalBody = document.getElementById('preview-body');
  var modalDownload = document.getElementById('preview-download');

  function canPreview(type) {
    return ['image', 'pdf', 'audio', 'video', 'markdown', 'doc', 'data'].indexOf(type) !== -1;
  }

  function renderFilters() {
    var types = ['all'];
    state.items.forEach(function (it) {
      var t = it.type || 'other';
      if (types.indexOf(t) === -1) types.push(t);
    });

    filtersEl.innerHTML = types.map(function (t) {
      var active = state.activeType === t ? ' active' : '';
      var label = TYPE_LABELS[t] || t;
      return '<button type="button" class="fg-filter-btn' + active + '" data-type="' +
        Prompt2siteUtils.escapeHtml(t) + '">' + Prompt2siteUtils.escapeHtml(label) + '</button>';
    }).join('');
  }

  function renderItems() {
    var q = state.query.toLowerCase();
    var filtered = state.items.filter(function (it) {
      var t = it.type || 'other';
      var matchType = state.activeType === 'all' || t === state.activeType;
      var matchQuery = !q || (it.name && it.name.toLowerCase().indexOf(q) !== -1) ||
        (it.description && it.description.toLowerCase().indexOf(q) !== -1);
      return matchType && matchQuery;
    });

    counterEl.textContent = filtered.length + (filtered.length === 1 ? ' archivo' : ' archivos');
    container.className = state.view === 'list' ? 'fg-list' : 'fg-grid';

    if (filtered.length === 0) {
      container.innerHTML = '<div class="sh-empty">No se encontraron archivos que coincidan con el filtro.</div>';
      return;
    }

    container.innerHTML = filtered.map(function (it, idx) {
      var t = it.type || 'other';
      var icon = TYPE_ICONS[t] || TYPE_ICONS.other;
      var size = it.extra && it.extra.size ? Prompt2siteUtils.formatBytes(it.extra.size) : '';
      var ext = it.extra && it.extra.extension ? it.extra.extension : '';
      var metaParts = [TYPE_LABELS[t] || t];
      if (ext) metaParts.push(ext);
      if (size) metaParts.push(size);

      var thumbSrc = it.thumb || (t === 'image' ? it.entry : '');
      var thumbHtml = thumbSrc
        ? '<img src="' + Prompt2siteUtils.escapeHtml(thumbSrc) + '" alt="' + Prompt2siteUtils.escapeHtml(it.name) + '" loading="lazy">'
        : '<span>' + icon + '</span>';

      var previewBtn = canPreview(t) && it.entry
        ? '<button type="button" class="fg-btn" data-preview="' + idx + '">Vista previa</button>'
        : '';

      var downloadBtn = it.entry
        ? '<a class="fg-btn fg-btn-primary" href="' + Prompt2siteUtils.escapeHtml(it.entry) + '" download>Descargar</a>'
        : '';

      return '<article class="fg-card">' +
        '<div class="fg-thumb">' + thumbHtml + '</div>' +
        '<div class="fg-info">' +
          '<div class="fg-name" title="' + Prompt2siteUtils.escapeHtml(it.name) + '">' + Prompt2siteUtils.escapeHtml(it.name) + '</div>' +
          '<div class="fg-meta">' + Prompt2siteUtils.escapeHtml(metaParts.join(' · ')) + '</div>' +
          (it.description ? '<div class="fg-meta">' + Prompt2siteUtils.escapeHtml(it.description) + '</div>' : '') +
        '</div>' +
        '<div class="fg-actions">' + previewBtn + downloadBtn + '</div>' +
      '</article>';
    }).join('');

    container.querySelectorAll('[data-preview]').forEach(function (btn) {
      btn.addEventListener('click', function () {
        var idx = Number(btn.getAttribute('data-preview'));
        openPreview(filtered[idx]);
      });
    });
  }

  async function openPreview(item) {
    if (!item || !item.entry) return;
    modalTitle.textContent = item.name || 'Vista previa';
    modalDownload.href = item.entry;
    modalBody.innerHTML = '<p>Cargando vista previa...</p>';
    modal.hidden = false;

    var url = Prompt2siteUtils.escapeHtml(item.entry);
    var t = item.type || 'other';

    if (t === 'image') {
      modalBody.innerHTML = '<img src="' + url + '" alt="' + Prompt2siteUtils.escapeHtml(item.name) + '">';
    } else if (t === 'pdf') {
      modalBody.innerHTML = '<iframe src="' + url + '" title="' + Prompt2siteUtils.escapeHtml(item.name) + '"></iframe>';
    } else if (t === 'audio') {
      modalBody.innerHTML = '<audio controls autoplay src="' + url + '"></audio>';
    } else if (t === 'video') {
      modalBody.innerHTML = '<video controls autoplay src="' + url + '"></video>';
    } else if (t === 'markdown') {
      try {
        var res = await fetch(item.entry);
        var text = await res.text();
        modalBody.innerHTML = '<div class="fg-markdown">' + Prompt2siteUtils.parseMarkdown(text) + '</div>';
      } catch (e) {
        modalBody.innerHTML = '<p>No se pudo cargar el documento.</p>';
      }
    } else {
      try {
        var resTxt = await fetch(item.entry);
        var raw = await resTxt.text();
        modalBody.innerHTML = '<pre class="fg-markdown"><code>' + Prompt2siteUtils.escapeHtml(raw) + '</code></pre>';
      } catch (e) {
        modalBody.innerHTML = '<p>No se pudo previsualizar este archivo.</p>';
      }
    }
  }

  function closePreview() {
    modal.hidden = true;
    modalBody.innerHTML = '';
  }

  document.getElementById('preview-close').addEventListener('click', closePreview);
  document.getElementById('preview-backdrop').addEventListener('click', closePreview);
  document.addEventListener('keydown', function (e) {
    if (e.key === 'Escape' && !modal.hidden) closePreview();
  });

  searchInput.addEventListener('input', function () {
    state.query = searchInput.value || '';
    renderItems();
  });

  filtersEl.addEventListener('click', function (e) {
    var btn = e.target.closest('[data-type]');
    if (!btn) return;
    state.activeType = btn.getAttribute('data-type');
    renderFilters();
    renderItems();
  });

  btnGrid.addEventListener('click', function () {
    state.view = 'grid';
    btnGrid.classList.add('active');
    btnGrid.setAttribute('aria-pressed', 'true');
    btnList.classList.remove('active');
    btnList.setAttribute('aria-pressed', 'false');
    renderItems();
  });

  btnList.addEventListener('click', function () {
    state.view = 'list';
    btnList.classList.add('active');
    btnList.setAttribute('aria-pressed', 'true');
    btnGrid.classList.remove('active');
    btnGrid.setAttribute('aria-pressed', 'false');
    renderItems();
  });

  Prompt2siteUtils.loadContent().then(function (data) {
    state.items = Array.isArray(data.items) ? data.items : [];
    renderFilters();
    renderItems();
  }).catch(function (err) {
    container.innerHTML = '<div class="sh-empty">' + Prompt2siteUtils.escapeHtml(err.message) + '</div>';
  });
})();
