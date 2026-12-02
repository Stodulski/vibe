/* FAQ accordion: animates the answer's height, which a CSS transition can't do on its
   own because a closed <details> skips its content from layout.

   An item stays [open] while it collapses (otherwise the answer disappears at once),
   so `is-closing` marks that phase: the CSS fades the text out during it, and a click
   in the middle reverses the animation from the current height. */
const DURATION = 350;
/* Matches the old padding-bottom, now baked into the animated height (see global.css). */
const ANSWER_GAP = 20;
const reduceMotion = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
const timers = new WeakMap();

const answerOf = (item) => item.querySelector('p');
const openHeight = (content) => content.scrollHeight + ANSWER_GAP;
const isExpanded = (item) => item.open && !item.classList.contains('is-closing');

function animate(item, to, onDone) {
  clearTimeout(timers.get(item));
  timers.delete(item);
  const content = answerOf(item);
  /* Start from the rendered height, so a reversed animation continues from where it is. */
  content.style.height = content.getBoundingClientRect().height + 'px';
  void content.offsetHeight; /* commit the starting height before changing it */
  content.style.height = to + 'px';
  if (reduceMotion) {
    if (onDone) onDone();
    return;
  }
  timers.set(item, setTimeout(() => {
    timers.delete(item);
    if (onDone) onDone();
  }, DURATION + 20));
}

function closeItem(item) {
  item.classList.add('is-closing');
  animate(item, 0, () => {
    item.classList.remove('is-closing');
    item.open = false;
    answerOf(item).style.height = '';
  });
}

function openItem(item) {
  item.parentElement.querySelectorAll('.faq-item[open]').forEach((other) => {
    if (other !== item && isExpanded(other)) closeItem(other);
  });
  item.classList.remove('is-closing');
  item.open = true;
  /* The height stays pinned while open: clearing it would fall back to the closed height:0. */
  animate(item, openHeight(answerOf(item)));
}

/* Re-pin every settled open answer, after the web font swaps in or the width changes. */
function remeasure() {
  document.querySelectorAll('.faq-item[open]').forEach((item) => {
    if (timers.has(item) || !isExpanded(item)) return;
    const content = answerOf(item);
    content.style.height = 'auto';
    content.style.height = openHeight(content) + 'px';
  });
}

document.querySelectorAll('.faq-item').forEach((item) => {
  const content = answerOf(item);
  /* name="faq" makes the list exclusive without JS, but the browser then shuts the
     previous item at once when another opens, skipping its close animation. */
  item.removeAttribute('name');
  /* Items open in the markup (the first one) start pinned instead of collapsed. */
  if (item.open) content.style.height = openHeight(content) + 'px';
  item.querySelector('summary').addEventListener('click', (e) => {
    e.preventDefault();
    if (isExpanded(item)) closeItem(item);
    else openItem(item);
  });
  /* Find-in-page can open an item without a click: pin its height too. */
  item.addEventListener('toggle', () => {
    if (timers.has(item)) return;
    if (item.open && !content.style.height) content.style.height = openHeight(content) + 'px';
    if (!item.open) content.style.height = '';
  });
});

if (document.fonts) document.fonts.ready.then(remeasure);
let resizeTimer;
window.addEventListener('resize', () => {
  clearTimeout(resizeTimer);
  resizeTimer = setTimeout(remeasure, 150);
});
