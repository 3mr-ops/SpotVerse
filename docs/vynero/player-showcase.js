for (const demo of document.querySelectorAll('[data-player-demo]')) {
  const toggle = demo.querySelector('[data-toggle]');
  const cover = demo.querySelector('.player-track img');
  const progress = demo.querySelector('.player-progress span');
  let art = 0;
  demo.addEventListener('change', (event) => {
    if (event.target.name === 'player-layout') demo.dataset.mode = event.target.value;
  });
  toggle.addEventListener('click', () => {
    const playing = demo.toggleAttribute('data-playing');
    toggle.setAttribute('aria-label', playing ? toggle.dataset.pause : toggle.dataset.play);
    progress.style.width = playing ? '56%' : '32%';
  });
  for (const button of demo.querySelectorAll('[data-step]')) {
    button.addEventListener('click', () => {
      art = (art + Number(button.dataset.step) + 4) % 4;
      cover.style.transform = 'rotate(' + art * 90 + 'deg)';
      demo.removeAttribute('data-playing');
      toggle.setAttribute('aria-label', toggle.dataset.play);
      progress.style.width = '12%';
    });
  }
}
