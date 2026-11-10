(function () {
  'use strict';

  var GAMEPAD_SVG = '<svg class="wg-gamepad-fallback" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">' +
    '<line x1="6" y1="12" x2="10" y2="12"></line>' +
    '<line x1="8" y1="10" x2="8" y2="14"></line>' +
    '<line x1="15" y1="13" x2="15.01" y2="13"></line>' +
    '<line x1="18" y1="11" x2="18.01" y2="11"></line>' +
    '<rect x="2" y="6" width="20" height="12" rx="4"></rect>' +
  '</svg>';

  var games = [];
  var grid = document.getElementById('games-grid');
  var counter = document.getElementById('game-counter');
  var playerSection = document.getElementById('player-section');
  var playerTitle = document.getElementById('player-title');
  var playerStage = document.getElementById('player-stage');
  var playerOpenTab = document.getElementById('player-open-tab');

  function render() {
    counter.textContent = games.length + (games.length === 1 ? ' juego' : ' juegos');
    if (games.length === 0) {
      grid.innerHTML = '<div class="sh-empty">No se detectaron juegos WebAssembly en esta colección.</div>';
      return;
    }

    grid.innerHTML = games.map(function (g, idx) {
      var thumbHtml = g.thumb
        ? '<img src="' + Prompt2siteUtils.escapeHtml(g.thumb) + '" alt="' + Prompt2siteUtils.escapeHtml(g.name) + '" loading="lazy">'
        : GAMEPAD_SVG;
      var desc = g.description || 'Demo interactiva WebAssembly';

      return '<article class="wg-card">' +
        '<div class="wg-thumb">' + thumbHtml + '</div>' +
        '<div class="wg-card-body">' +
          '<h3 class="wg-card-title">' + Prompt2siteUtils.escapeHtml(g.name) + '</h3>' +
          '<p class="wg-card-desc">' + Prompt2siteUtils.escapeHtml(desc) + '</p>' +
        '</div>' +
        '<div class="wg-card-footer">' +
          '<button type="button" class="wg-btn wg-btn-play" data-play="' + idx + '">▶ Jugar</button>' +
          (g.entry ? '<a class="wg-btn" href="' + Prompt2siteUtils.escapeHtml(g.entry) + '" target="_blank" rel="noopener" aria-label="Abrir ' + Prompt2siteUtils.escapeHtml(g.name) + ' en nueva pestaña">↗</a>' : '') +
        '</div>' +
      '</article>';
    }).join('');

    grid.querySelectorAll('[data-play]').forEach(function (btn) {
      btn.addEventListener('click', function () {
        launchGame(games[Number(btn.getAttribute('data-play'))]);
      });
    });
  }

  async function launchGame(game) {
    if (!game || !game.entry) return;
    playerTitle.textContent = game.name || 'Jugando';
    var entry = game.entry;
    var htmlEntry = (game.extra && game.extra.html) ? game.extra.html : '';
    var targetUrl = entry.toLowerCase().endsWith('.html') ? entry : (htmlEntry || entry);
    playerOpenTab.href = targetUrl;
    playerSection.hidden = false;
    playerSection.scrollIntoView({ behavior: 'smooth', block: 'start' });

    if (targetUrl.toLowerCase().endsWith('.html')) {
      playerStage.innerHTML = '<iframe src="' + Prompt2siteUtils.escapeHtml(targetUrl) + '" title="' + Prompt2siteUtils.escapeHtml(game.name) + '" allow="autoplay; fullscreen; gamepad"></iframe>';
      return;
    }

    // Si el entry es directamente un .wasm, verificamos y compilamos el módulo WebAssembly.
    if (entry.toLowerCase().endsWith('.wasm') && typeof WebAssembly !== 'undefined') {
      playerStage.innerHTML = '<div class="wg-wasm-status">Cargando módulo WebAssembly ' + Prompt2siteUtils.escapeHtml(entry) + '...</div>';
      try {
        var res = await fetch(entry);
        var buf = await res.arrayBuffer();
        var mod = await WebAssembly.compile(buf);
        var exportsList = WebAssembly.Module.exports(mod).map(function (e) { return e.name + ' (' + e.kind + ')'; });
        playerStage.innerHTML = '<div class="wg-wasm-status">' +
          '<p>✅ Módulo <strong>' + Prompt2siteUtils.escapeHtml(game.name) + '</strong> compilado correctamente (' + Prompt2siteUtils.formatBytes(buf.byteLength) + ').</p>' +
          '<p style="margin-top:0.5rem;color:#94a3b8">Exports detectados: ' + Prompt2siteUtils.escapeHtml(exportsList.join(', ') || 'ninguno') + '</p>' +
          '<p style="margin-top:1rem"><a class="wg-btn wg-btn-play" href="' + Prompt2siteUtils.escapeHtml(entry) + '" download>Descargar binario .wasm</a></p>' +
        '</div>';
      } catch (err) {
        playerStage.innerHTML = '<div class="wg-wasm-status">Error al inicializar WASM: ' + Prompt2siteUtils.escapeHtml(err.message) + '</div>';
      }
      return;
    }

    playerStage.innerHTML = '<iframe src="' + Prompt2siteUtils.escapeHtml(entry) + '" title="' + Prompt2siteUtils.escapeHtml(game.name) + '"></iframe>';
  }

  document.getElementById('player-close').addEventListener('click', function () {
    playerSection.hidden = true;
    playerStage.innerHTML = '';
  });

  document.getElementById('player-fullscreen').addEventListener('click', function () {
    if (playerStage.requestFullscreen) {
      playerStage.requestFullscreen();
    }
  });

  Prompt2siteUtils.loadContent().then(function (data) {
    games = Array.isArray(data.items) ? data.items : [];
    render();
  }).catch(function (err) {
    grid.innerHTML = '<div class="sh-empty">' + Prompt2siteUtils.escapeHtml(err.message) + '</div>';
  });
})();
