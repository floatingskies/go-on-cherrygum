// Small progressive enhancement: mark the navigation entry that matches the
// current url. The server already renders `active`, this only fixes edge cases
// such as a 404 page or a subpath visit.
(function () {
  "use strict";

  var path = window.location.pathname.replace(/\/+$/, "") || "/";
  var links = document.querySelectorAll(".site-nav a");

  links.forEach(function (link) {
    var target = new URL(link.href, window.location.origin).pathname.replace(/\/+$/, "") || "/";
    if (target !== "/" && (path === target || path.indexOf(target + "/") === 0)) {
      links.forEach(function (other) {
        other.classList.remove("active");
        other.removeAttribute("aria-current");
      });
      link.classList.add("active");
      link.setAttribute("aria-current", "page");
    }
  });
})();
