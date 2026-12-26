/* Progressive enhancement: links remain usable without JavaScript. */
document.querySelectorAll('[data-showcase]').forEach(showcase => {
  const links = [...showcase.querySelectorAll('[data-showcase-view]')];
  let image = showcase.querySelector('[data-showcase-image]');
  const open = showcase.querySelector('[data-showcase-open]');
  const full = showcase.querySelector('[data-showcase-full]');
  const label = showcase.querySelector('[data-showcase-label]');
  const caption = showcase.querySelector('[data-showcase-caption]');
  const index = showcase.querySelector('[data-showcase-index]');
  if (!image || !open || !full || !label || !caption || !index || links.length < 2) return;

  const interval = 6000;
  const motion = matchMedia('(prefers-reduced-motion: reduce)');
  const arabic = document.documentElement.lang.startsWith('ar');
  let active = Math.max(0, links.findIndex(link => link.getAttribute('aria-current') === 'true'));
  let timer = 0, generation = 0, outgoing = null;
  let hovered = showcase.matches(':hover'), inView = !('IntersectionObserver' in window);
  let paused = motion.matches, automatic = false;

  // Keep the manual selector and full-size links intact. A real pause button
  // lets touch and keyboard users stop rotation as well.
  const control = document.createElement('button');
  control.type = 'button';
  control.className = 'record-showcase-rotation';
  const actions = document.createElement('span');
  actions.className = 'record-showcase-actions';
  index.before(actions);
  actions.append(control, index);

  function updateControl() {
    control.textContent = paused ? (arabic ? 'تشغيل' : 'Play') : (arabic ? 'إيقاف مؤقت' : 'Pause');
    control.setAttribute('aria-label', paused
      ? (arabic ? 'تشغيل التبديل التلقائي' : 'Play automatic preview rotation')
      : (arabic ? 'إيقاف التبديل التلقائي مؤقتاً' : 'Pause automatic preview rotation'));
  }
  function canRotate() {
    return !paused && !hovered && !document.hidden && inView &&
      !showcase.querySelector(':focus-visible') && !document.querySelector('.vynero-lightbox[open]');
  }
  function schedule() {
    clearTimeout(timer);
    timer = 0;
    if (canRotate()) timer = setTimeout(() => select((active + 1) % links.length, true), interval);
    else if (automatic) { ++generation; automatic = false; }
  }
  function clearOutgoing() {
    if (outgoing) { outgoing.remove(); outgoing = null; }
  }

  async function select(next, auto = false) {
    clearTimeout(timer);
    const ticket = ++generation;
    automatic = auto;
    if (next === active || (auto && !canRotate())) {
      automatic = false;
      schedule();
      return;
    }
    const link = links[next];
    const candidate = new Image();
    candidate.src = link.href;
    try {
      await candidate.decode();
    } catch {
      if (ticket === generation) { automatic = false; schedule(); }
      return; // A failed image leaves the previous complete render visible.
    }
    if (ticket !== generation) return;
    automatic = false;
    if (auto && !canRotate()) { schedule(); return; }

    clearOutgoing();
    const previous = image;
    candidate.setAttribute('data-showcase-image', '');
    candidate.setAttribute('width', previous.getAttribute('width') || '1920');
    candidate.setAttribute('height', previous.getAttribute('height') || '1080');
    candidate.alt = link.dataset.viewName;
    candidate.decoding = 'async';
    previous.replaceWith(candidate);
    image = candidate;
    if (!motion.matches) {
      previous.removeAttribute('data-showcase-image');
      previous.alt = '';
      previous.setAttribute('aria-hidden', 'true');
      previous.classList.add('record-showcase-outgoing');
      outgoing = previous;
      open.append(previous);
      const cleanup = () => { if (outgoing === previous) clearOutgoing(); };
      previous.addEventListener('animationend', cleanup, {once:true});
      previous.addEventListener('animationcancel', cleanup, {once:true});
    }

    active = next;
    open.href = full.href = link.href;
    open.setAttribute('aria-label', link.dataset.viewName);
    label.textContent = link.dataset.viewLabel;
    caption.setAttribute('aria-live', auto ? 'off' : 'polite');
    const title = document.createElement('strong');
    title.textContent = link.dataset.viewName;
    caption.replaceChildren(title, document.createTextNode(' · ' + link.dataset.viewCaption));
    index.textContent = link.dataset.viewIndex + ' / ' + String(links.length).padStart(2, '0');
    links.forEach(other => other.removeAttribute('aria-current'));
    link.setAttribute('aria-current', 'true');
    schedule();
  }

  links.forEach((link, i) => link.addEventListener('click', event => {
    if (event.button !== 0 || event.ctrlKey || event.metaKey || event.shiftKey || event.altKey) return;
    event.preventDefault();
    select(i);
  }));
  control.addEventListener('click', () => { paused = !paused; updateControl(); schedule(); });
  showcase.addEventListener('pointerenter', event => {
    if (event.pointerType !== 'touch') { hovered = true; schedule(); }
  });
  showcase.addEventListener('pointerleave', () => { hovered = false; schedule(); });
  showcase.addEventListener('focusin', schedule);
  showcase.addEventListener('focusout', () => setTimeout(schedule, 0));
  document.addEventListener('visibilitychange', schedule);
  document.addEventListener('vynero:lightbox', schedule);
  motion.addEventListener('change', () => {
    if (motion.matches) { paused = true; clearOutgoing(); updateControl(); }
    schedule();
  });
  if ('IntersectionObserver' in window) {
    new IntersectionObserver(([entry]) => {
      inView = entry.isIntersecting;
      schedule();
    }, {threshold: 0}).observe(showcase);
  }
  updateControl();
  schedule();
});

/* Local screenshot links open in a native, keyboard-accessible gallery. */
(() => {
  if (typeof HTMLDialogElement === 'undefined' || !HTMLDialogElement.prototype.showModal) return;
  const arabic = document.documentElement.lang.startsWith('ar');
  const rtl = document.documentElement.dir === 'rtl';
  const dialog = document.createElement('dialog');
  dialog.className = 'vynero-lightbox';
  dialog.setAttribute('aria-label', arabic ? 'معاينة الصور' : 'Screenshot preview');
  const close = document.createElement('button');
  close.type = 'button';
  close.className = 'vynero-lightbox-close';
  close.textContent = '×';
  close.setAttribute('aria-label', arabic ? 'إغلاق المعاينة' : 'Close preview');
  const frame = document.createElement('div');
  frame.className = 'vynero-lightbox-frame';
  const picture = document.createElement('img');
  picture.alt = '';
  picture.decoding = 'async';
  frame.append(picture);

  function arrow(physicalSide, step) {
    const button = document.createElement('button');
    button.type = 'button';
    button.className = 'vynero-lightbox-arrow vynero-lightbox-' + physicalSide;
    button.textContent = physicalSide === 'left' ? '‹' : '›';
    button.setAttribute('aria-label', step < 0 ?
      (arabic ? 'الصورة السابقة' : 'Previous image') :
      (arabic ? 'الصورة التالية' : 'Next image'));
    button.addEventListener('click', () => move(step));
    return button;
  }
  const left = arrow('left', rtl ? 1 : -1);
  const right = arrow('right', rtl ? -1 : 1);
  const count = document.createElement('bdi');
  count.className = 'vynero-lightbox-count';
  count.setAttribute('aria-live', 'polite');
  dialog.append(frame, left, right, count, close);
  document.body.append(dialog);

  let opener = null, photos = [], position = 0, generation = 0;
  let previousOverflow = '';
  const fallbackAlt = arabic ? 'لقطة شاشة من التطبيق' : 'App screenshot';

  function imageURL(value) {
    if (!value) return null;
    const url = new URL(value, location.href);
    return url.origin === location.origin && /\.(?:webp|png|jpe?g|avif|gif)$/i.test(url.pathname) ? url.href : null;
  }
  function altFor(link) {
    return link.dataset.viewName || link.querySelector('img')?.alt ||
      link.closest('.lookbook')?.querySelector('.lookbook-name')?.textContent ||
      link.getAttribute('aria-label') ||
      link.closest('figure')?.querySelector('figcaption strong')?.textContent || fallbackAlt;
  }
  function photoList(trigger, url, alt) {
    const items = [];
    const add = (value, title) => {
      const src = imageURL(value);
      if (src && !items.some(item => item.src === src)) items.push({src, alt:title || fallbackAlt});
    };
    const hero = trigger.closest('[data-showcase]');
    const player = trigger.closest('[data-player-lookbook]');
    const section = trigger.closest('section');
    if (hero) {
      hero.querySelectorAll('[data-showcase-view]').forEach(a => add(a.href, altFor(a)));
    } else if (player) {
      player.querySelectorAll('[data-player-style]').forEach(fig => {
        const img = fig.querySelector('img');
        const title = img?.alt || fig.querySelector('figcaption')?.textContent;
        add(img?.src, title + ' · ' + (arabic ? 'أفقي' : 'horizontal'));
        add(fig.dataset.vertical, title + ' · ' + (arabic ? 'عمودي' : 'vertical'));
      });
    } else if (section?.hasAttribute('data-gallery')) {
      section.querySelectorAll('a.real-capture[href]').forEach(a => add(a.href, altFor(a)));
    } else if (section) {
      section.querySelectorAll('a[href]:not([data-showcase-view])').forEach(a => add(a.href, altFor(a)));
    }
    if (!items.some(item => item.src === url)) items.unshift({src:url,alt:alt || fallbackAlt});
    return items;
  }
  function updateCount() {
    left.hidden = right.hidden = count.hidden = photos.length < 2;
    count.textContent = String(position + 1).padStart(2,'0') + ' / ' + String(photos.length).padStart(2,'0');
  }
  function move(delta) {
    if (!dialog.open || photos.length < 2) return;
    position = (position + delta + photos.length) % photos.length;
    const ticket = ++generation;
    const photo = photos[position];
    // Load and decode first, keeping the previous complete photo visible.
    const candidate = new Image();
    candidate.src = photo.src;
    candidate.decode().then(() => {
      if (!dialog.open || ticket !== generation) return;
      picture.src = photo.src;
      picture.alt = photo.alt;
      updateCount();
    }).catch(() => {
      if (ticket !== generation) return;
      // Preserve current image if the next asset is unavailable.
      position = Math.max(0, photos.findIndex(item => item.src === picture.src));
      updateCount();
    });
  }
  function show(url, alt, trigger) {
    if (dialog.open) return;
    opener = trigger;
    photos = photoList(trigger, url, alt);
    position = photos.findIndex(item => item.src === url);
    ++generation;
    picture.src = url;
    picture.alt = alt || fallbackAlt;
    updateCount();
    previousOverflow = document.documentElement.style.overflow;
    document.documentElement.style.overflow = 'hidden';
    dialog.showModal();
    close.focus({preventScroll:true});
    document.dispatchEvent(new Event('vynero:lightbox'));
  }
  dialog.addEventListener('keydown', event => {
    if (event.key === 'ArrowLeft' || event.key === 'ArrowRight') {
      event.preventDefault();
      move((event.key === 'ArrowLeft' ? -1 : 1) * (rtl ? -1 : 1));
    }
  });
  close.addEventListener('click', () => dialog.close());
  dialog.addEventListener('click', event => { if (event.target === dialog) dialog.close(); });
  dialog.addEventListener('close', () => {
    ++generation;
    document.documentElement.style.overflow = previousOverflow;
    picture.removeAttribute('src');
    photos = [];
    if (opener?.isConnected) opener.focus({preventScroll:true});
    opener = null;
    document.dispatchEvent(new Event('vynero:lightbox'));
  });

  // Preserve download/navigation links and thumbnail selectors; only actual
  // image URLs on this site open here. Delegation covers dynamic lookbooks.
  document.addEventListener('click', event => {
    if (event.defaultPrevented || event.button !== 0 || event.ctrlKey || event.metaKey || event.altKey || event.shiftKey) return;
    const link = event.target.closest('a[href]');
    if (!link || link.hasAttribute('download') || link.hasAttribute('data-showcase-view')) return;
    const src = imageURL(link.href);
    if (!src) return;
    event.preventDefault();
    show(src, altFor(link), link);
  });

  // The standalone horizontal and vertical taskbar renders are not links.
  // Leave their layout untouched while exposing a separate accessible action.
  document.querySelectorAll('.player-render-horizontal,.player-render-vertical').forEach(img => {
    img.tabIndex = 0;
    img.setAttribute('role', 'button');
    img.classList.add('vynero-lightbox-trigger');
    const activate = () => { const url=imageURL(img.getAttribute('src')); if (url) show(url, img.alt, img); };
    img.addEventListener('click', activate);
    img.addEventListener('keydown', event => {
      if (event.key === 'Enter' || event.key === ' ') { event.preventDefault(); activate(); }
    });
  });
})();
