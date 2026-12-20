// Entry point (layouts/partials/js.html). Everything here enhances server-rendered HTML;
// the site works without it.
import { initTheme, initFavourites, initRandom, initKeys, initLightbox, initShare, initTermFilter, initRecent } from "./ui.js";
import { initExplorer } from "./explorer.js";

initTheme();
initFavourites();
initRandom();
initKeys();
initLightbox();
initShare();
initTermFilter();
initRecent();
const explorer = document.querySelector("[data-explorer]");
if (explorer) initExplorer(explorer);
