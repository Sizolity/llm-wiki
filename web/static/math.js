// Render LaTeX math placeholders emitted by the Go renderer with KaTeX.
(function () {
  function renderMath(root) {
    if (!root || typeof katex === "undefined") return;
    var nodes = root.querySelectorAll("[data-math-tex]");
    for (var i = 0; i < nodes.length; i++) {
      var el = nodes[i];
      if (el.getAttribute("data-math-rendered") === "1") continue;
      var tex = el.getAttribute("data-math-tex");
      if (tex === null) continue;
      var display = el.getAttribute("data-math-display") === "1";
      try {
        katex.render(tex, el, {
          displayMode: display,
          throwOnError: false,
          strict: "ignore",
          trust: false,
          output: "htmlAndMathml",
        });
        el.setAttribute("data-math-rendered", "1");
      } catch (err) {
        el.classList.add("math-error");
      }
    }
  }

  window.renderWikiMath = renderMath;

  document.addEventListener("DOMContentLoaded", function () {
    renderMath(document.getElementById("content") || document.body);
  });

  document.addEventListener("htmx:afterSwap", function (evt) {
    var target = evt.detail && evt.detail.target ? evt.detail.target : document.getElementById("content");
    renderMath(target || document.getElementById("content") || document.body);
  });
})();
