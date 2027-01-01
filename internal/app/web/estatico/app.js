'use strict';
const $ = (s, r = document) => r.querySelector(s), $$ = (s, r = document) => [...r.querySelectorAll(s)];
const aviso = $('#aviso');
function avisa(t) { aviso.textContent = t; clearTimeout(avisa.t); avisa.t = setTimeout(() => { aviso.textContent = ''; }, 7000); }
const pendiente = sessionStorage.getItem('aviso');
if (pendiente) { sessionStorage.removeItem('aviso'); avisa(pendiente); }

// Los formularios se envían sin recargar: si algo falla, no se pierde lo escrito.
document.addEventListener('submit', async ev => {
  const f = ev.target;
  if (f.method !== 'post') return;
  ev.preventDefault();
  if (f.dataset.confirmar && !confirm(f.dataset.confirmar)) return;
  const botones = $$('button', f).filter(b => !b.disabled);
  const datos = new FormData(f);
  botones.forEach(b => { b.disabled = true; });
  $('.errform', f)?.remove();
  let error;
  try {
    const r = await fetch(f.getAttribute('action') || location.href, { method: 'POST', body: datos, headers: { 'X-Parcial': '1' } });
    const j = await r.json();
    if (r.ok) {
      if (j.mensaje) sessionStorage.setItem('aviso', j.mensaje);
      const destino = new URL(j.ir, location.href);
      const mismaPagina = destino.pathname + destino.search === location.pathname + location.search;
      location.href = destino;
      if (mismaPagina) location.reload();
      return;
    }
    error = j.error;
  } catch {
    error = 'No hay conexión con el servidor. Comprueba que está encendido y vuelve a intentarlo: lo escrito sigue aquí.';
  }
  botones.forEach(b => { b.disabled = false; });
  const p = Object.assign(document.createElement('p'), { className: 'errform', textContent: error, tabIndex: -1 });
  p.setAttribute('role', 'alert');
  f.prepend(p);
  p.focus();
});

$('.menu')?.addEventListener('click', e => {
  e.target.setAttribute('aria-expanded', $('#nav').classList.toggle('abierto'));
});
$$('[data-imprimir]').forEach(b => b.addEventListener('click', () => print()));

// Apartados de la ficha: sin JavaScript se ven todos seguidos.
const pest = $('.pest');
if (pest) {
  const muestra = () => {
    const id = location.hash.slice(1), hay = $$('.panel').some(p => p.id === id);
    $$('.panel').forEach((p, i) => { p.hidden = hay ? p.id !== id : i > 0; });
    $$('a', pest).forEach((a, i) => {
      if (hay ? a.hash === '#' + id : i === 0) a.setAttribute('aria-current', 'true');
      else a.removeAttribute('aria-current');
    });
  };
  pest.addEventListener('click', e => {
    if (!e.target.hash) return;
    e.preventDefault();
    history.replaceState(null, '', e.target.hash);
    muestra();
  });
  addEventListener('hashchange', muestra);
  muestra();
}

// Comprobación de las reglas al elegir destino. El servidor vuelve a validarlas al guardar.
$$('[data-evaluar]').forEach(f => {
  const caja = $('[data-resultado]', f), exc = $('[data-excepcion]', f);
  let turno = 0;
  f.destino.addEventListener('change', async () => {
    const mio = ++turno;
    exc.hidden = true;
    caja.textContent = '';
    if (!f.destino.value) return;
    try {
      const r = await fetch('/evaluar?animal=' + f.dataset.evaluar + '&destino=' + encodeURIComponent(f.destino.value), { headers: { 'X-Parcial': '1' } });
      if (!r.ok) throw new Error(r.status);
      const t = await r.text();
      if (mio !== turno) return;
      caja.innerHTML = t; // HTML generado y escapado por el servidor
      const b = $('[data-salvable]', caja);
      exc.hidden = b?.dataset.salvable !== 'true';
      const vet = $('[data-vet]', exc);
      if (vet) vet.hidden = !b?.dataset.sanitario;
    } catch {
      if (mio === turno) caja.textContent = 'No se han podido comprobar las reglas. Se comprobarán al guardar.';
    }
  });
});

// Edición del plano con ratón, dedo o teclado.
const plano = $('#plano'), guardar = $('#guardar-plano');
$('#editar-plano')?.addEventListener('click', e => {
  e.target.hidden = true;
  guardar.hidden = false;
  plano.classList.add('editando');
  const salas = $$('.sala', plano), lim = (n, a, b) => Math.max(a, Math.min(b, n));
  const pon = (s, x, y, w, h) => {
    w = lim(w, 2, 12); h = lim(h, 1, 12); x = lim(x, 0, 12 - w); y = lim(y, 0, 199);
    Object.assign(s.dataset, { x, y, w, h });
    for (const [k, v] of Object.entries({ x, y, w, h })) s.style.setProperty('--' + k, v);
    guardar.posiciones.value = salas.map(t => [t.dataset.id, ...lee(t)].join(',')).join(';');
  };
  const lee = s => ['x', 'y', 'w', 'h'].map(k => +s.dataset[k]);
  for (const s of salas) {
    pon(s, ...lee(s));
    s.tabIndex = 0;
    s.addEventListener('keydown', k => {
      const d = { ArrowLeft: [-1, 0], ArrowRight: [1, 0], ArrowUp: [0, -1], ArrowDown: [0, 1] }[k.key];
      if (!d) return;
      k.preventDefault();
      const [x, y, w, h] = lee(s);
      if (k.shiftKey) pon(s, x, y, Math.min(w + d[0], 12 - x), h + d[1]);
      else pon(s, x + d[0], y + d[1], w, h);
    });
    s.addEventListener('pointerdown', p => {
      if (p.button) return;
      p.preventDefault();
      s.focus();
      s.setPointerCapture(p.pointerId);
      s.classList.add('moviendo');
      const caja = s.getBoundingClientRect(), [x, y, w, h] = lee(s);
      const col = plano.getBoundingClientRect().width / 12, fila = caja.height / h;
      const estira = caja.right - p.clientX < 24 && caja.bottom - p.clientY < 24;
      const mueve = m => {
        const dx = Math.round((m.clientX - p.clientX) / col), dy = Math.round((m.clientY - p.clientY) / fila);
        if (estira) pon(s, x, y, Math.min(w + dx, 12 - x), h + dy);
        else pon(s, x + dx, y + dy, w, h);
      };
      const suelta = () => { s.classList.remove('moviendo'); s.removeEventListener('pointermove', mueve); };
      s.addEventListener('pointermove', mueve);
      s.addEventListener('pointerup', suelta, { once: true });
      s.addEventListener('pointercancel', suelta, { once: true });
    });
  }
});
