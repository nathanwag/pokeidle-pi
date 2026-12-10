// O cabeçalho de cada conta do PokeIdle Deck, dentro da página do jogo no servidor: nome, estado, há quanto tempo está
// aberta, ⏻ desligar, ⟳ recarregar, 🛒 recompra (a janela do Deck) e ⚡ ULTRA. Fala com o pokeidle serve pela ponte do
// CDP (window.__deckChamar, um binding que só existe com o serve conectado), sem rede. As cores são as do Deck
// (Theme.cs e Ui.cs).
(() => {
  if (window.top !== window || window.__deckUi) return;
  window.__deckUi = true;

  const ALTURA = 26;

  // O jogo escolhe a escala e a altura do layout (--vh) pela innerHeight (escala-ui.js, que guarda o leitor ao
  // carregar). Este script roda antes dele: a altura que o jogo vê já vem sem o cabeçalho, e o jogo cabe inteiro
  // embaixo dele, sem barra de rolagem.
  const alturaDaJanela = Object.getOwnPropertyDescriptor(window, 'innerHeight') ?? Object.getOwnPropertyDescriptor(Window.prototype, 'innerHeight');
  if (alturaDaJanela?.get) {
    Object.defineProperty(window, 'innerHeight', {
      configurable: true, enumerable: true,
      get() { return alturaDaJanela.get.call(window) - ALTURA / (window.devicePixelRatio || 1); },
    });
  }

  // A ponte: pedido com id, resposta em __deckResposta(id, status, corpo). A página pede só a ação ("recarregar",
  // "recompra", "conta" para saber o nome): a ponte já sabe de qual conta ela é.
  let seq = 0;
  const esperando = new Map();
  window.__deckResposta = (id, status, corpo) => {
    const p = esperando.get(id);
    if (!p) return;
    esperando.delete(id);
    let dados = null;
    try { dados = JSON.parse(corpo); } catch { }
    if (status >= 200 && status < 300) p.ok(dados);
    else p.falha(new Error(dados?.erro || `erro ${status}`));
  };
  const api = (metodo, acao, corpo) => new Promise((ok, falha) => {
    if (typeof window.__deckChamar !== 'function') return falha(new Error('sem conexão com o servidor (pokeidle-painel)'));
    const id = ++seq;
    esperando.set(id, { ok, falha });
    window.__deckChamar(JSON.stringify({ id, metodo, acao, corpo: corpo == null ? '' : JSON.stringify(corpo) }));
    setTimeout(() => { if (esperando.delete(id)) falha(new Error('o servidor não respondeu')); }, 20000);
  });

  // O número da conta, perguntado à ponte uma vez por documento (o binding sobrevive às recargas da página).
  let numero = null, perguntando = false;
  const conhecerConta = () => {
    if (numero != null || perguntando || typeof window.__deckChamar !== 'function') return;
    perguntando = true;
    api('GET', 'conta').then((c) => { numero = c.n; atualizar(); }).catch(() => { }).finally(() => { perguntando = false; });
  };

  const ICONES = {
    power: '<path d="M12 3v8"/><path d="M6.3 6.3a8 8 0 1 0 11.4 0"/>',
    reload: '<path d="M20 12a8 8 0 1 1-2.3-5.7"/><path d="M20 4v5h-5"/>',
    cart: '<circle cx="9" cy="20" r="1.4"/><circle cx="18" cy="20" r="1.4"/><path d="M2.5 3.5h3l2.6 12h11l2-8.5H6.4"/>',
    bolt: '<path d="M13 2 4 14h7l-1 8 9-12h-7z"/>',
    swords: '<path d="M14.5 17.5 3 6V3h3l11.5 11.5"/><path d="m13 19 6-6"/><path d="m16 16 4 4"/><path d="m19 21 2-2"/><path d="M9.5 6.5 13 3h3v3l-3.5 3.5"/>',
    ballot: '<rect x="3" y="11" width="18" height="10" rx="2"/><path d="M8 11V5h8v6"/><path d="M10 8h4"/>',
  };
  const icone = (nome) => `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">${ICONES[nome]}</svg>`;

  const CSS = `
    :host { all: initial; }
    * { box-sizing: border-box; font-family: "Segoe UI", Inter, "Noto Sans", sans-serif; font-feature-settings: "tnum" 1; }
    .barra { position: fixed; top: 0; left: 0; right: 0; height: ${ALTURA}px; z-index: 2147483647; display: flex;
      align-items: center; gap: 8px; padding: 0 6px 0 10px; background: #191921; border-bottom: 1px solid #30303e;
      color: #e4e4ee; font-size: 12px; user-select: none; }
    .nome { font-weight: 600; }
    .ponto { width: 8px; height: 8px; border-radius: 50%; background: #8a8a9e; flex: none; }
    .ponto.ok { background: #2ecc71; } .ponto.warn { background: #f1c40f; } .ponto.bad { background: #e74c3c; }
    .tempo, .aviso { color: #8a8a9e; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
    .aviso.warn { color: #f1c40f; } .aviso.bad { color: #e74c3c; }
    .espaco { flex: 1; }
    .btn { width: 24px; height: 22px; display: grid; place-items: center; border: 0; border-radius: 6px;
      background: transparent; color: #8a8a9e; cursor: pointer; padding: 0; }
    .btn svg { width: 15px; height: 15px; }
    .btn:hover { background: #2c2c3a; color: #e4e4ee; }
    .btn.on { color: #2ecc71; } .btn.accent { color: #7c5cff; } .btn.warn { color: #f1c40f; } .btn.vote { color: #ff9800; }
    .btn[hidden] { display: none; }
    .menu { position: fixed; top: ${ALTURA + 2}px; right: 40px; z-index: 2147483647; min-width: 230px; background: #1f1f2a;
      border: 1px solid #30303e; border-radius: 8px; padding: 6px; color: #e4e4ee; font-size: 12.5px; box-shadow: 0 8px 24px rgba(0,0,0,.5); }
    .menu[hidden] { display: none; }
    .menu .sec { color: #8a8a9e; font-size: 11.5px; padding: 6px 8px 3px; }
    .menu button { display: block; width: 100%; text-align: left; background: transparent; border: 0; color: #e4e4ee;
      padding: 5px 8px 5px 24px; border-radius: 5px; cursor: pointer; font: inherit; position: relative; }
    .menu button:hover { background: #2c2c3a; }
    .menu button.sel::before { content: "✓"; position: absolute; left: 8px; color: #7c5cff; }
    .fundo { position: fixed; inset: 0; z-index: 2147483647; background: rgba(0,0,0,.55); display: grid; place-items: center; }
    .janela { width: 720px; max-height: calc(100vh - 40px); overflow: auto; background: #111117; border: 1px solid #30303e;
      border-radius: 10px; color: #e4e4ee; font-size: 13px; box-shadow: 0 12px 40px rgba(0,0,0,.6); }
    .topo { display: flex; align-items: center; gap: 12px; padding: 14px 14px 0; }
    .titulo { font-size: 14px; font-weight: 600; }
    .pill { padding: 2px 9px; border-radius: 999px; font-size: 11.5px; background: #24242f; color: #8a8a9e; }
    .pill.ok { background: rgba(46,204,113,.15); color: #2ecc71; } .pill.warn { background: rgba(241,196,15,.15); color: #f1c40f; }
    .pill.bad { background: rgba(231,76,60,.15); color: #e74c3c; }
    .corpo { padding: 14px; display: grid; grid-template-columns: 1fr 1fr; gap: 12px; }
    .card { background: #191921; border: 1px solid #30303e; border-radius: 8px; padding: 12px; display: grid; gap: 10px; align-content: start; }
    .card.largo { grid-column: 1 / -1; }
    .cab { display: flex; align-items: center; justify-content: space-between; }
    .canto { color: #8a8a9e; font-size: 12px; }
    .linha { display: flex; align-items: center; gap: 10px; flex-wrap: wrap; }
    .mudo { color: #8a8a9e; }
    label.sw { display: inline-flex; align-items: center; gap: 8px; cursor: pointer; }
    label.sw input { appearance: none; width: 30px; height: 17px; border-radius: 999px; background: #2c2c3a; position: relative;
      cursor: pointer; margin: 0; transition: background .15s; flex: none; }
    label.sw input::after { content: ""; position: absolute; top: 2px; left: 2px; width: 13px; height: 13px; border-radius: 50%;
      background: #8a8a9e; transition: left .15s, background .15s; }
    label.sw input:checked { background: #7c5cff; } label.sw input:checked::after { left: 15px; background: #fff; }
    label.sw.forte { font-weight: 600; }
    select, input.num { background: #14141b; color: #e4e4ee; border: 1px solid #30303e; border-radius: 6px; height: 28px;
      padding: 0 8px; font-size: 13px; outline: none; }
    select:focus, input.num:focus { border-color: #7c5cff; }
    select { width: 100%; } input.num { width: 130px; text-align: right; }
    .rodape { display: flex; align-items: center; justify-content: space-between; padding: 12px 14px; border-top: 1px solid #24242f;
      color: #8a8a9e; font-size: 12px; }
    button.fechar { background: transparent; color: #e4e4ee; border: 1px solid #30303e; border-radius: 6px; height: 28px;
      padding: 0 14px; cursor: pointer; font-size: 13px; }
    button.fechar:hover { background: #2c2c3a; }
    .registro { grid-column: 1 / -1; }
    .registro .alterna { cursor: pointer; color: #8a8a9e; }
    .registro pre { margin: 8px 0 0; background: #14141b; border: 1px solid #30303e; border-radius: 6px; padding: 8px;
      max-height: 120px; overflow: auto; font: 11.5px Consolas, "DejaVu Sans Mono", monospace; color: #cfcfe0; white-space: pre-wrap; }
    .erro { color: #e74c3c; }
    .janela.caixa { width: 420px; }
    .caixa .texto { margin: 0; padding: 10px 14px 4px; color: #b8b8c8; line-height: 1.45; font-size: 13px; }
    .botoes { display: flex; gap: 8px; }
    button.fechar.perigo { background: #e74c3c; border-color: #e74c3c; color: #fff; }
    button.fechar.perigo:hover { background: #c0392b; }
  `;

  const host = document.createElement('pokeidle-deck');
  const raiz = host.attachShadow({ mode: 'open' });
  raiz.innerHTML = `<style>${CSS}</style>
    <div class="barra">
      <span class="ponto"></span><span class="nome">Conta</span><span class="tempo"></span><span class="aviso"></span>
      <span class="espaco"></span>
      <button class="btn" data-acao="power" title="Desligar esta conta (o navegador dela fecha; o quadro fica com o ⏻ Iniciar)">${icone('power')}</button>
      <button class="btn" data-acao="reload" title="Recarregar">${icone('reload')}</button>
      <button class="btn" data-acao="cart" title="Recompra">${icone('cart')}</button>
      <button class="btn" data-acao="pvp" title="Fila de PvP (botão direito: tela e velocidade das partidas)">${icone('swords')}</button>
      <button class="btn voto" data-acao="voto" title="Voto no IdleHub" hidden>${icone('ballot')}</button>
      <button class="btn" data-acao="ultra" title="ULTRA">${icone('bolt')}</button>
    </div>
    <div class="menu" hidden></div>`;
  const $ = (s) => raiz.querySelector(s);

  // O perfil abre com zoom de 80% (o do Deck) e o jogo ainda põe um zoom próprio no <html> (escala-ui.js): o
  // cabeçalho desfaz os dois para ficar no tamanho real, como o do Deck, que fica fora da página. O jogo ocupa html e
  // body a 100%: o html perde a altura do cabeçalho, e o jogo desce.
  const estilo = document.createElement('style');
  let escala = 0;
  const ajustar = () => {
    const doJogo = parseFloat(document.documentElement?.style.zoom) || 1;
    const k = 1 / ((window.devicePixelRatio || 1) * doJogo);
    if (Math.abs(k - escala) < 0.001) return;
    escala = k;
    host.style.zoom = String(k);
    const h = ALTURA * k;
    estilo.textContent = `html { margin-top: ${h}px !important; height: calc(100% - ${h}px) !important; overflow: hidden !important; }`;
  };
  const montar = () => {
    if (!document.documentElement) return requestAnimationFrame(montar);
    document.documentElement.appendChild(host);
    document.documentElement.appendChild(estilo);
    ajustar();
  };
  window.addEventListener('resize', ajustar);
  montar();

  const vis = (s) => { const el = document.querySelector(s); return !!el && !el.classList.contains('hidden'); };
  const ultraLigado = () => document.documentElement.classList.contains('modo-ultra');
  const fmtTempo = (ms) => {
    const m = Math.floor(ms / 60000);
    return m < 60 ? `há ${m} min` : `há ${Math.floor(m / 60)}h${String(m % 60).padStart(2, '0')}`;
  };
  const nomeConta = () => (numero ? `Conta ${numero}` : 'conta');
  const fmt = (n) => Math.round(Number(n) || 0).toLocaleString('pt-BR');

  function atualizar() {
    conhecerConta();
    ajustar();
    $('.nome').textContent = nomeConta().replace(/^c/, 'C');
    $('.tempo').textContent = fmtTempo(performance.now());
    let tom = '', aviso = '';
    if (vis('#sessao-tomada')) { tom = 'bad'; aviso = 'conta aberta em outro lugar'; }
    else if (vis('#portal') && vis('#login')) { tom = 'warn'; aviso = 'na tela de login'; }
    else if (vis('#app')) tom = 'ok';
    else aviso = 'carregando…';
    if (typeof window.__deckChamar !== 'function') { aviso = (aviso ? aviso + ' · ' : '') + 'sem conexão com o servidor'; tom ||= 'warn'; }
    $('.ponto').className = `ponto ${tom}`;
    const a = $('.aviso');
    a.className = `aviso ${tom === 'ok' ? '' : tom}`;
    a.textContent = aviso;
    const r = window.__deckRecompra?.summary();
    const cart = $('[data-acao=cart]');
    cart.className = `btn ${r?.on ? (r.connected ? 'on' : 'warn') : ''}`;
    cart.title = r?.on ? (r.connected ? 'Recompra ligada' : 'Recompra ligada, esperando o jogo conectar') : 'Recompra desligada';
    $('[data-acao=ultra]').className = `btn ${ultraLigado() ? 'accent' : ''}`;
    // ⚔ como no Deck: verde na fila, amarelo esperando, apagado desligado; a dica com o tempo e as partidas.
    let p = null;
    try { p = window.__deckPvp?.status(); } catch { }
    const pvp = $('[data-acao=pvp]');
    pvp.className = `btn ${!p?.on ? '' : p.na ? 'on' : 'warn'}`;
    pvp.title = !p?.on ? 'Fila de PvP desligada (clique para ligar; botão direito: tela e velocidade)'
      : [p.na ? `Na fila há ${dur(p.naSegundos)}` : p.esperaSegundos > 0 ? `Esperando ${dur(p.esperaSegundos)} para a próxima` : 'Entrando na fila…',
        `${p.wins || 0} vitórias, ${p.losses || 0} derrotas desde que ligou`,
        p.semCena === 'ultra' ? 'Tela ULTRA ligada: o jogo esconde as partidas (só o aviso do resultado)' : '',
        p.vip ? 'VIP: a auto-fila do jogo segue com a página fechada' : ''].filter(Boolean).join('\n');
    if (janela) janela.atualizar(r);
  }
  const dur = (s) => { s = Math.max(0, Math.round(s || 0)); return s >= 3600 ? `${Math.floor(s / 3600)} h ${String(Math.floor(s % 3600 / 60)).padStart(2, '0')}` : s >= 60 ? `${Math.floor(s / 60)} min` : `${s} s`; };
  setInterval(atualizar, 2000);

  // 🗳 Voto no IdleHub.io: a mesma consulta do botão da urna do jogo (POST /idlehub/me com a sessão da conta), como o Deck.
  let voto = null;
  async function consultarVoto() {
    try {
      const s = JSON.parse(localStorage.getItem('sessao') ?? 'null');
      if (!s?.token || location.hostname !== 'pokeidle.io') { voto = null; return; }
      const r = await fetch('/idlehub/me', { method: 'POST', headers: { 'content-type': 'application/json' }, body: JSON.stringify({ token: s.token }) });
      const d = await r.json().catch(() => null);
      if (!r.ok || !d) { voto = null; return; }
      const nick = d.identificador ?? s.nick ?? '';
      voto = { ativo: !!d.ativo, livreEm: Date.now() + (Number(d.esperaMs) || 0), votos: d.votos || 0, noPar: d.noPar || 0,
        porPar: d.porPar || 0, url: /^https:\/\/([a-z0-9-]+\.)?idlehub\.io\//.test(d.url || '') ? d.url
          : `https://idlehub.io/votar/pokeidle-io${/^[A-Za-z0-9_-]{1,64}$/.test(nick) ? `?jogador=${encodeURIComponent(nick)}` : ''}` };
    } catch { voto = null; }
    desenharVoto();
  }
  function desenharVoto() {
    const b = $('[data-acao=voto]');
    b.hidden = !voto?.ativo;
    if (!voto?.ativo) return;
    const falta = voto.livreEm - Date.now();
    b.className = `btn voto ${falta <= 0 ? 'vote' : ''}`;
    b.title = (falta <= 0 ? 'Voto no IdleHub liberado: clique para votar' : `Próximo voto em ${dur(falta / 1000)}`)
      + `\n${voto.votos} votos` + (voto.porPar ? ` · ${voto.noPar} de ${voto.porPar} para o próximo 💎` : '');
  }
  setTimeout(consultarVoto, 5000);
  setInterval(consultarVoto, 5 * 60000);
  setInterval(desenharVoto, 30000);

  // Botão direito no ⚔: como as partidas aparecem e a velocidade (vale com a fila ligada, a partir da próxima partida).
  const menu = $('.menu');
  raiz.addEventListener('contextmenu', async (e) => {
    if (!e.target.closest('[data-acao=pvp]')) return;
    e.preventDefault();
    let cfg;
    try { cfg = await api('GET', 'pvp'); } catch (err) { avisar(err.message); return; }
    const op = (campo, valor, texto) => `<button data-campo="${campo}" data-valor="${valor}" class="${cfg[campo] === valor ? 'sel' : ''}">${texto}</button>`;
    menu.innerHTML = '<div class="sec">Tela da batalha</div>' + op('tela', 'off', 'Escondida (o jogo só avisa o resultado)')
      + op('tela', 'mini', 'Minimizada (a janelinha do canto)') + op('tela', 'completa', 'Mostrada (o replay na tela)')
      + '<div class="sec">Velocidade</div>' + op('vel', 0, 'A do jogo') + [1, 2, 4, 8, 16, 32].map((v) => op('vel', v, `${v}×`)).join('');
    menu.hidden = false;
    menu.onclick = async (ev) => {
      const b = ev.target.closest('[data-campo]');
      if (!b) return;
      const v = b.dataset.campo === 'vel' ? Number(b.dataset.valor) : b.dataset.valor;
      try { await api('PUT', 'pvp', { ...cfg, [b.dataset.campo]: v }); } catch (err) { avisar(err.message); }
      menu.hidden = true;
    };
  });
  document.addEventListener('click', () => { menu.hidden = true; }, true);

  raiz.addEventListener('click', async (e) => {
    const b = e.target.closest('[data-acao]');
    if (!b) return;
    try {
      if (b.dataset.acao === 'power') {
        if (await confirmar(`Desligar a ${nomeConta()}?`, 'O navegador dela fecha e o quadro fica vazio, com o ⏻ para iniciar de novo. A meia-noite não reabre conta desligada.', 'Desligar'))
          await api('POST', 'desligar');
      } else if (b.dataset.acao === 'reload') {
        await api('POST', 'recarregar');
      } else if (b.dataset.acao === 'ultra') {
        await api('POST', 'ultra', { on: !ultraLigado() });
      } else if (b.dataset.acao === 'cart') {
        abrirRecompra();
      } else if (b.dataset.acao === 'pvp') {
        const cfg = await api('GET', 'pvp');
        await api('PUT', 'pvp', { ...cfg, on: !cfg.on });
      } else if (b.dataset.acao === 'voto') {
        if (voto?.url) window.open(voto.url, '_blank');
        setTimeout(consultarVoto, 60000);
      }
    } catch (err) {
      avisar(err.message);
    }
    setTimeout(atualizar, 300);
  });

  // As caixas do Deck (escuras, botão com o verbo, o que desliga em vermelho), no lugar do confirm/alert do navegador.
  function caixa(titulo, texto, botoes) {
    return new Promise((fim) => {
      const f = document.createElement('div');
      f.className = 'fundo';
      f.innerHTML = `<div class="janela caixa" role="alertdialog"><div class="topo"><span class="titulo"></span></div>
        <p class="texto"></p><div class="rodape"><span></span><span class="botoes"></span></div></div>`;
      f.querySelector('.titulo').textContent = titulo;
      f.querySelector('.texto').textContent = texto;
      const lugar = f.querySelector('.botoes');
      for (const [rotulo, valor, classe] of botoes) {
        const b = document.createElement('button');
        b.className = `fechar ${classe || ''}`;
        b.textContent = rotulo;
        b.onclick = () => { f.remove(); fim(valor); };
        lugar.appendChild(b);
      }
      f.addEventListener('click', (e) => { if (e.target === f) { f.remove(); fim(false); } });
      raiz.appendChild(f);
      lugar.lastChild?.focus();
    });
  }
  const confirmar = (titulo, texto, verbo) => caixa(titulo, texto, [['Cancelar', false], [verbo, true, 'perigo']]);
  const avisar = (texto) => caixa('PokeIdle Server', texto, [['Fechar', true]]);

  // Duplo clique no cabeçalho amplia a conta (ou volta para a grade), como no Deck.
  raiz.addEventListener('dblclick', async (e) => {
    if (e.target.closest('button') || !e.target.closest('.barra')) return;
    try { await api('POST', 'ampliar'); } catch (err) { avisar(err.message); }
  });

  // A janela de recompra do Deck (RestockWindow.cs): Pokébola e Revives lado a lado, Poções embaixo, ouro mínimo e o
  // registro recolhido. Vale na hora, sem salvar.
  let janela = null;
  const BOLAS = [[1, 'Poke Ball'], [2, 'Great Ball'], [3, 'Super Ball'], [4, 'Ultra Ball']];

  async function abrirRecompra() {
    let cfg;
    try { cfg = await api('GET', 'recompra'); } catch (err) { avisar(err.message); return; }
    const fundo = document.createElement('div');
    fundo.className = 'fundo';
    fundo.innerHTML = `
      <div class="janela" role="dialog" aria-label="Recompra">
        <div class="topo">
          <label class="sw forte"><input type="checkbox" data-c="on">Recompra ligada</label>
          <span class="pill" data-v="estado">desligada</span>
          <span class="espaco"></span><span class="mudo titulo">Recompra · ${nomeConta()}</span>
        </div>
        <div class="corpo">
          <div class="card">
            <div class="cab"><label class="sw forte"><input type="checkbox" data-c="balls.on">Pokébola</label><span class="canto" data-v="bolaTem"></span></div>
            <select data-c="balls.id"></select>
            <div class="linha"><span class="mudo">Comprar</span><input class="num" data-c="balls.buy" inputmode="numeric"></div>
            <div class="linha"><span class="mudo">quando tiver menos de</span><input class="num" data-c="balls.below" inputmode="numeric"></div>
          </div>
          <div class="card">
            <div class="cab"><label class="sw forte"><input type="checkbox" data-c="revives.on">Revives</label><span class="canto" data-v="reviveTem"></span></div>
            <div class="mudo" style="height:28px;display:flex;align-items:center">sempre o mais barato</div>
            <div class="linha"><span class="mudo">Comprar</span><input class="num" data-c="revives.buy" inputmode="numeric"></div>
            <div class="linha"><span class="mudo">quando tiver menos de</span><input class="num" data-c="revives.below" inputmode="numeric"></div>
          </div>
          <div class="card largo">
            <div class="cab"><label class="sw forte"><input type="checkbox" data-c="potions.on">Poções</label><span class="canto" data-v="pocaoTem"></span></div>
            <select data-c="potions.id" style="width:420px"></select>
            <div class="linha"><span class="mudo">Comprar</span><input class="num" data-c="potions.buy" inputmode="numeric">
              <span class="mudo" style="margin-left:14px">quando tiver menos de</span><input class="num" data-c="potions.below" inputmode="numeric"></div>
            <label class="sw"><input type="checkbox" data-c="potionFirst">Pôr a poção escolhida em 1º na fila da automação "Usar Poções"</label>
            <div class="mudo" data-v="pocaoInfo" style="font-size:12px"></div>
          </div>
          <div class="linha" style="grid-column:1/-1"><span>Nunca deixar o ouro abaixo de</span><input class="num" data-c="goldFloor" inputmode="numeric" style="width:170px"><span class="mudo" data-v="ouro"></span></div>
          <div class="registro"><span class="alterna">▸ Registro <span class="pill" data-v="nlog">0</span></span><pre hidden></pre></div>
        </div>
        <div class="rodape"><span data-v="salvo">Vale na hora, sem salvar.</span><button class="fechar">Fechar</button></div>
      </div>`;
    raiz.appendChild(fundo);
    const q = (s) => fundo.querySelector(s);
    const campo = (k) => q(`[data-c="${k}"]`);
    const ler = (k) => k.split('.').reduce((o, p) => o?.[p], cfg);
    const gravar = (k, v) => { const ps = k.split('.'); let o = cfg; for (const p of ps.slice(0, -1)) o = o[p]; o[ps.at(-1)] = v; };

    const bolas = campo('balls.id');
    bolas.innerHTML = BOLAS.map(([id, nome]) => `<option value="${id}">${nome}</option>`).join('');
    const pocoes = campo('potions.id');
    pocoes.innerHTML = '<option value="0">Melhor custo-benefício (no pokémon ativo)</option>';

    for (const el of fundo.querySelectorAll('[data-c]')) {
      const k = el.dataset.c, v = ler(k);
      if (el.type === 'checkbox') el.checked = !!v;
      else if (el.tagName === 'SELECT') el.value = String(v ?? 0);
      else el.value = fmt(v);
    }

    let timer = null;
    const salvar = () => {
      clearTimeout(timer);
      timer = setTimeout(async () => {
        try {
          cfg = await api('PUT', 'recompra', cfg);
          q('[data-v=salvo]').textContent = 'Vale na hora, sem salvar. ✓ aplicado';
          q('[data-v=salvo]').className = '';
        } catch (err) {
          q('[data-v=salvo]').textContent = err.message;
          q('[data-v=salvo]').className = 'erro';
        }
      }, 500);
    };
    fundo.addEventListener('change', (e) => {
      const el = e.target.closest('[data-c]');
      if (!el) return;
      const k = el.dataset.c;
      if (el.type === 'checkbox') gravar(k, el.checked);
      else if (el.tagName === 'SELECT') gravar(k, Number(el.value));
      else { const v = Number(String(el.value).replace(/\D/g, '')) || 0; gravar(k, v); el.value = fmt(v); }
      salvar();
    });
    q('.alterna').addEventListener('click', () => { const p = q('.registro pre'); p.hidden = !p.hidden; q('.alterna').firstChild.textContent = p.hidden ? '▸ Registro ' : '▾ Registro '; });
    const fechar = () => { fundo.remove(); janela = null; };
    q('.fechar').addEventListener('click', fechar);
    fundo.addEventListener('click', (e) => { if (e.target === fundo) fechar(); });

    let pocoesMontadas = false;
    janela = {
      atualizar(r) {
        const estado = q('[data-v=estado]');
        const on = q('[data-c=on]').checked;
        estado.textContent = !on ? 'desligada' : !r?.connected ? 'esperando o jogo' : r.paused ? 'pausa de 2 min' : 'ligada';
        estado.className = `pill ${!on ? '' : !r?.connected ? 'warn' : r.paused ? 'bad' : 'ok'}`;
        if (!r || !r.connected) return;
        const bola = r.balls?.find((b) => b.id === Number(bolas.value));
        q('[data-v=bolaTem]').textContent = bola ? `tem ${fmt(bola.have)} · ${fmt(bola.price)} ouro` : '';
        if (r.balls?.length && bolas.options.length !== r.balls.length) {
          const atual = bolas.value;
          bolas.innerHTML = r.balls.map((b) => `<option value="${b.id}">${b.name}</option>`).join('');
          bolas.value = atual;
        }
        q('[data-v=reviveTem]').textContent = `tem ${fmt(r.revives?.reduce((s, x) => s + x.have, 0))}`;
        q('[data-v=pocaoTem]').textContent = `tem ${fmt(r.potions?.reduce((s, x) => s + x.have, 0))}`;
        if (!pocoesMontadas && r.potions?.length) {
          pocoesMontadas = true;
          const atual = pocoes.value;
          pocoes.innerHTML = '<option value="0">Melhor custo-benefício (no pokémon ativo)</option>' + r.potions.map((p) =>
            `<option value="${p.id}">${p.name} · ${fmt(p.price)} ouro · ${p.healPct > 0 ? Math.round(p.healPct * 100) + '% do HP' : fmt(p.heal) + ' HP'}</option>`).join('');
          pocoes.value = atual;
        }
        const escolhida = r.potions?.find((p) => p.id === r.potionId);
        q('[data-v=pocaoInfo]').textContent = escolhida
          ? `Compra: ${escolhida.name}${escolhida.cost != null ? ` (${escolhida.cost.toFixed(2).replace('.', ',')} ouro por HP útil)` : ''}`
            + (r.maxHp ? ` · HP do ativo ${fmt(r.maxHp)}, usa abaixo de ${Math.round((r.threshold || 0.3) * 100)}%` : '')
          : '';
        q('[data-v=ouro]').textContent = `ouro agora: ${fmt(r.gold)}`;
        q('[data-v=nlog]').textContent = String(r.log?.length || 0);
        q('.registro pre').textContent = (r.log || []).slice().reverse().join('\n');
      },
    };
    janela.atualizar(window.__deckRecompra?.summary());
  }
  conhecerConta();
})();
