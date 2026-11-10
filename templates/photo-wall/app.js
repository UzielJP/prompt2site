(function () {
  'use strict';

  var photos = [];
  var currentIndex = -1;

  var grid = document.getElementById('masonry-grid');
  var counter = document.getElementById('photo-counter');
  var lightbox = document.getElementById('lightbox');
  var lbImg = document.getElementById('lightbox-img');
  var lbCaption = document.getElementById('lightbox-caption');

  function render() {
    counter.textContent = photos.length + (photos.length === 1 ? ' foto' : ' fotos');
    if (photos.length === 0) {
      grid.className = '';
      grid.innerHTML = '<div class="sh-empty">No hay fotos para mostrar en esta galería.</div>';
      return;
    }
    grid.className = 'pw-masonry';
    grid.innerHTML = photos.map(function (item, idx) {
      var src = Prompt2siteUtils.escapeHtml(item.thumb || item.entry);
      var name = Prompt2siteUtils.escapeHtml(item.name || ('Foto ' + (idx + 1)));
      return '<button type="button" class="pw-item" data-index="' + idx + '" aria-label="Ver ' + name + '">' +
        '<img src="' + src + '" alt="' + name + '" loading="lazy">' +
        '<div class="pw-item-caption">' + name + '</div>' +
      '</button>';
    }).join('');

    grid.querySelectorAll('[data-index]').forEach(function (el) {
      el.addEventListener('click', function () {
        openLightbox(Number(el.getAttribute('data-index')));
      });
    });
  }

  function openLightbox(idx) {
    if (idx < 0 || idx >= photos.length) return;
    currentIndex = idx;
    var item = photos[currentIndex];
    lbImg.src = item.entry || item.thumb || '';
    lbImg.alt = item.name || '';
    lbCaption.textContent = item.name + (item.description ? ' — ' + item.description : '') +
      ' (' + (currentIndex + 1) + ' / ' + photos.length + ')';
    lightbox.hidden = false;
  }

  function closeLightbox() {
    lightbox.hidden = true;
    lbImg.src = 'data:image/gif;base64,R0lGODlhAQABAAAAACw=';
    currentIndex = -1;
  }

  function stepLightbox(delta) {
    if (photos.length === 0 || currentIndex === -1) return;
    var next = (currentIndex + delta + photos.length) % photos.length;
    openLightbox(next);
  }

  document.getElementById('lightbox-close').addEventListener('click', closeLightbox);
  document.getElementById('lightbox-backdrop').addEventListener('click', closeLightbox);
  document.getElementById('lightbox-prev').addEventListener('click', function () { stepLightbox(-1); });
  document.getElementById('lightbox-next').addEventListener('click', function () { stepLightbox(1); });

  document.addEventListener('keydown', function (e) {
    if (lightbox.hidden) return;
    if (e.key === 'Escape') closeLightbox();
    if (e.key === 'ArrowLeft') stepLightbox(-1);
    if (e.key === 'ArrowRight') stepLightbox(1);
  });

  Prompt2siteUtils.loadContent().then(function (data) {
    photos = Array.isArray(data.items) ? data.items : [];
    render();
  }).catch(function (err) {
    grid.innerHTML = '<div class="sh-empty">' + Prompt2siteUtils.escapeHtml(err.message) + '</div>';
  });
})();
