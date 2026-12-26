/* Progressive enhancement: no autoplay or animation loop. Links remain
   valid full-size image links when JavaScript is unavailable. */
document.querySelectorAll('[data-showcase]').forEach(showcase => {
  const links = [...showcase.querySelectorAll('[data-showcase-view]')];
  const image = showcase.querySelector('[data-showcase-image]');
  const open = showcase.querySelector('[data-showcase-open]');
  const full = showcase.querySelector('[data-showcase-full]');
  const label = showcase.querySelector('[data-showcase-label]');
  const caption = showcase.querySelector('[data-showcase-caption]');
  const index = showcase.querySelector('[data-showcase-index]');
  if (!image || !open || !full || !label || !caption || !index) return;
  let generation = 0;
  links.forEach(link => link.addEventListener('click', event => {
    if (event.button !== 0 || event.ctrlKey || event.metaKey || event.shiftKey || event.altKey) return;
    event.preventDefault();
    const ticket = ++generation;
    if (link.getAttribute('aria-current') === 'true') return;
    const candidate = new Image();
    candidate.src = link.href;
    const commit = () => {
      if (ticket !== generation || !candidate.naturalWidth) return;
      image.src = link.href;
      image.alt = link.dataset.viewName;
      open.href = full.href = link.href;
      open.setAttribute('aria-label', link.dataset.viewName);
      label.textContent = link.dataset.viewLabel;
      const title = document.createElement('strong');
      title.textContent = link.dataset.viewName;
      caption.replaceChildren(title, document.createTextNode(' · ' + link.dataset.viewCaption));
      index.textContent = link.dataset.viewIndex + ' / ' + String(links.length).padStart(2, '0');
      links.forEach(other => other.removeAttribute('aria-current'));
      link.setAttribute('aria-current', 'true');
    };
    if (candidate.complete && candidate.naturalWidth) commit();
    else candidate.addEventListener('load', commit, {once:true});
    // A failed image leaves the previous complete render visible.
  }));
});
