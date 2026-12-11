// Connexion WebSocket avec reconnexion automatique ; pause() la ferme sans se reconnecter, resume() la rouvre
function connectWS(role, onMsg, onStatus) {
  let ws, timer, paused = false;
  const api = {
    send(o) { if (ws && ws.readyState === 1) { ws.send(JSON.stringify(o)); return true } return false },
    pause() { paused = true; clearTimeout(timer); if (ws) ws.close() },
    resume() { if (paused) { paused = false; open() } },
  };
  function open() {
    const proto = location.protocol === 'https:' ? 'wss' : 'ws';
    const s = ws = new WebSocket(`${proto}://${location.host}/ws?role=${role}`);
    s.onopen = () => { if (s === ws) { onStatus && onStatus(true); api.onopen && api.onopen() } };
    s.onmessage = e => { try { onMsg(JSON.parse(e.data)) } catch (err) { console.error(err) } };
    s.onclose = () => { if (s !== ws) return; onStatus && onStatus(false); clearTimeout(timer); if (!paused) timer = setTimeout(open, 1000) };
    s.onerror = () => s.close();
  }
  open();
  return api;
}
// Session expirée ou mot de passe changé : retour à la page de connexion (vérifié au plus toutes les 3 s)
let loginCheckAt = 0;
function loginGuard(next) {
  if (Date.now() - loginCheckAt < 3000) return; loginCheckAt = Date.now();
  fetch('/api/info').then(r => { if (r.status === 401) location.href = '/login?next=' + encodeURIComponent(next) }).catch(() => {});
}
const $ = id => document.getElementById(id);
// Initiales : « Alain Nicolas » → AN ; « Participant 12 » → P12 (un numéro est gardé en entier)
const initials = n => n.split(/\s+/).filter(Boolean).slice(0, 2).map(x => /^\d+$/.test(x) ? x : x[0].toUpperCase()).join('');
function esc(s) { return String(s).replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c])) }
function hhmm(ms) { return new Date(ms).toLocaleTimeString('fr-FR', { hour: '2-digit', minute: '2-digit', second: '2-digit' }) }

// ===== Grille de texte fixe, identique à la montre (firmware/src/main.cpp) =====
// 12 colonnes x 8 lignes = 96 caractères max. Coupure entre les mots ;
// un mot de plus de 12 lettres est coupé. Le bloc est centré (lignes et colonnes).
const GRID = { cols: 12, rows: 8, max: 96 };
function wrapGrid(text) {
  const C = GRID.cols, lines = [];
  for (const para of String(text).trim().split('\n')) {
    let line = [];
    for (let w of para.split(/[ \t]+/).filter(Boolean)) {
      w = [...w];
      if (line.length && line.length + 1 + w.length <= C) { line.push(' ', ...w); continue }
      if (line.length) { lines.push(line); line = [] }
      while (w.length > C) { lines.push(w.slice(0, C)); w = w.slice(C) }
      line = w;
    }
    lines.push(line);
  }
  while (lines.length && !lines[lines.length - 1].length) lines.pop();
  return { lines: lines.map(l => l.join('')), ok: lines.length <= GRID.rows };
}
// Rend la grille (8 x 12 cases) dans el. Les tailles viennent des variables CSS --cw / --ch / --fs.
function renderGrid(el, text) {
  const { lines } = wrapGrid(text || ''), shown = lines.slice(0, GRID.rows);
  const r0 = Math.floor((GRID.rows - shown.length) / 2);
  let h = '';
  for (let r = 0; r < GRID.rows; r++) {
    const l = [...(shown[r - r0] || '')], c0 = Math.floor((GRID.cols - l.length) / 2);
    for (let c = 0; c < GRID.cols; c++) h += `<span>${esc(l[c - c0] || '')}</span>`;
  }
  el.innerHTML = h;
}
(() => { const s = document.createElement('style'); s.textContent = `
.tgrid{display:grid;grid-template-columns:repeat(12,var(--cw));grid-template-rows:repeat(8,var(--ch));
  font-family:Menlo,Consolas,"DejaVu Sans Mono","Courier New",monospace;font-weight:700;font-size:var(--fs);line-height:1;color:inherit}
.tgrid span{display:flex;align-items:center;justify-content:center;overflow:visible}`;
  document.head.appendChild(s) })();

// ===== Disposition des cases, identique dans la Régie et sur la page public =====
// ids : montres affichées (par numéro) ; isMus(id) : musicien ?
// Calculée sur un écran de référence 16:9 : la structure ne dépend pas de la taille des fenêtres.
//  - Nombre impair (3 ou plus) : la dernière case passe en « demi-ligne », dans une colonne à droite,
//    centrée en hauteur (un musicien s'il y en a, sinon le dernier joueur).
//  - Les autres musiciens prennent la colonne la plus à droite, en partant du bas.
//  - Colonnes x lignes : celles qui donnent les plus grandes cases (un peu plus hautes que larges),
//    jamais une seule rangée à partir de 4 montres (2 x 2 plutôt que 4 grands rectangles).
// Renvoie { cols, rows, pos: { id: { row, col, span } } } (span = nombre de lignes couvertes, case centrée).
function showLayout(ids, isMus) {
  const W = 16, H = 9, RATIO = 1.15, N = ids.length, pos = {};
  if (!N) return { cols: 1, rows: 1, pos };
  const mus = ids.filter(isMus), players = ids.filter(id => !isMus(id));
  const half = N >= 3 && N % 2 === 1 ? (mus.length ? mus[mus.length - 1] : players[players.length - 1]) : null;
  const grid = ids.filter(id => id !== half), base = grid.length;
  let best = null;
  for (let c = 1; c <= base; c++) {
    const r = Math.ceil(base / c);
    if ((half != null || N >= 4) && r < 2) continue;  // demi-ligne, ou 4 montres et plus : au moins 2 lignes
    const s = Math.min(W / (c + (half != null ? 1 : 0)), H / r / RATIO);
    if (!best || s > best.s * 1.01) best = { c, r, s };
  }
  const { c, r } = best, slots = [];
  for (let row = 1; row <= r; row++) for (let col = 1; col <= c; col++) slots.push({ row, col });
  const gm = grid.filter(isMus), gp = grid.filter(id => !isMus(id));
  // musiciens : colonne la plus à droite, du bas vers le haut ; puis dans l'ordre de lecture (haut → bas)
  const ms = [...slots].sort((a, b) => b.col - a.col || b.row - a.row).slice(0, gm.length)
    .sort((a, b) => a.row - b.row || a.col - b.col);
  gm.forEach((id, i) => pos[id] = { ...ms[i], span: 1 });
  slots.filter(s => !ms.includes(s)).forEach((s, i) => { if (i < gp.length) pos[gp[i]] = { ...s, span: 1 } });
  if (half != null) pos[half] = { row: 1, col: c + 1, span: r };
  return { cols: c + (half != null ? 1 : 0), rows: r, pos };
}

// ===== Icônes fines (traits, couleur du texte) : pas d'emoji =====
const ICON = (() => {
  const svg = (d, s = 16) => `<svg viewBox="0 0 24 24" width="${s}" height="${s}" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${d}</svg>`;
  return {
    eye: svg('<path d="M2 12s3.6-7 10-7 10 7 10 7-3.6 7-10 7S2 12 2 12z"/><circle cx="12" cy="12" r="3"/>'),
    eyeOff: svg('<path d="M10.6 5.1A10.6 10.6 0 0 1 12 5c6.4 0 10 7 10 7a17 17 0 0 1-2.4 3.3M6.6 6.6C3.7 8.4 2 12 2 12s3.6 7 10 7c1.9 0 3.6-.6 5-1.5"/><path d="M9.9 9.9a3 3 0 0 0 4.2 4.2"/><path d="M3 3l18 18"/>'),
    trash: svg('<path d="M4 7h16"/><path d="M10 11v6M14 11v6"/><path d="M6 7l1 12a2 2 0 0 0 2 2h6a2 2 0 0 0 2-2l1-12"/><path d="M9 7V4h6v3"/>'),
    edit: svg('<path d="M15.5 4.5l4 4L8 20H4v-4L15.5 4.5z"/>'),
    caret: svg('<path d="M6 9l6 6 6-6"/>', 14),
    smile: svg('<circle cx="12" cy="12" r="9"/><path d="M8.3 14.2s1.4 2.3 3.7 2.3 3.7-2.3 3.7-2.3"/><path d="M9 9.6h.01M15 9.6h.01" stroke-width="2.6"/>', 30),
  };
})();
// Champ mot de passe : petit œil discret à droite (afficher / masquer)
function pwToggle(input) {
  const wrap = document.createElement('span'); wrap.className = 'pwwrap';
  input.parentNode.insertBefore(wrap, input); wrap.appendChild(input);
  const b = document.createElement('button'); b.type = 'button'; b.className = 'pweye'; b.tabIndex = -1;
  const set = show => { b.innerHTML = show ? ICON.eyeOff : ICON.eye; b.title = show ? 'Masquer le mot de passe' : 'Afficher le mot de passe' };
  b.onclick = () => { const show = input.type === 'password'; input.type = show ? 'text' : 'password'; set(show); input.focus() };
  set(false); wrap.appendChild(b);
}
(() => { const s = document.createElement('style'); s.textContent = `
.pwwrap{position:relative;display:inline-flex;align-items:center;flex:1;min-width:0}
.pwwrap>input{width:100%;padding-right:36px!important}
.pweye{position:absolute;right:4px;top:50%;transform:translateY(-50%);background:none!important;border:none!important;color:var(--pweye,#8b95a3);padding:6px;line-height:0;cursor:pointer;border-radius:6px}
.pweye:hover{color:var(--pweye-h,#e8ecf1)}
.ic{display:inline-flex;align-items:center;justify-content:center;line-height:0}`;
  document.head.appendChild(s) })();
