"use strict";
(() => {
  const clean = value => String(value || "").normalize("NFKD").replace(/\p{M}|\u0640/gu, "").toLocaleLowerCase().trim();
  document.querySelectorAll("[data-gallery]").forEach(section => {
    const controls = section.querySelector(".gallery-controls");
    const search = section.querySelector("[data-gallery-search]");
    const group = section.querySelector("[data-gallery-group]");
    const reset = section.querySelector("[data-gallery-reset]");
    const toggle = section.querySelector("[data-compact-toggle]");
    const output = section.querySelector("[data-gallery-output]");
    const grid = section.querySelector("[data-gallery-grid]");
    const empty = section.querySelector("[data-gallery-empty]");
    const cards = Array.from(grid.querySelectorAll("[data-capture-slot]"));
    const haystacks = cards.map(card => clean(card.dataset.search));
    const format = new Intl.NumberFormat(document.documentElement.lang === "ar" ? "ar" : "en", {useGrouping:false});
    let layoutChosen = false;
    const narrow = window.matchMedia("(max-width: 700px)");
    const hasRealCaptures = !!grid.querySelector(".real-capture");
    const compact = state => {
      grid.classList.toggle("is-compact", state);
      toggle.setAttribute("aria-pressed", String(state));
    };
    const update = () => {
      const term = clean(search.value);
      let shown = 0;
      cards.forEach((card, index) => {
        const match = (!term || term.split(/\s+/).every(word => haystacks[index].includes(word))) && (group.value === "all" || card.dataset.group === group.value);
        card.hidden = !match;
        shown += Number(match);
      });
      const value = section.dataset.showing + " " + format.format(shown) + " " + section.dataset.of + " " + format.format(cards.length) + " " + section.dataset.entries;
      if (output.textContent !== value) output.textContent = value;
      empty.hidden = shown !== 0;
      grid.hidden = shown === 0;
    };
    search.addEventListener("input", update);
    group.addEventListener("change", update);
    reset.addEventListener("click", () => {search.value = "";group.value = "all";update();search.focus();});
    toggle.addEventListener("click", () => {layoutChosen=true;compact(toggle.getAttribute("aria-pressed") !== "true");});
    narrow.addEventListener("change", e => { if (!layoutChosen) compact(e.matches && !hasRealCaptures); });
    compact(narrow.matches && !hasRealCaptures);
    update();
    controls.hidden = false;
  });
})();
