// Small helpers for the Hermes pages. Everything except the shopping view works
// without this file; it only makes the extra actions fold away.

// "Altre azioni" on a list row: shows or hides the row's extra buttons.
document.addEventListener("click", function (e) {
  var btn = e.target.closest("[data-more]");
  if (!btn) return;
  var panel = document.getElementById(btn.getAttribute("aria-controls"));
  var open = btn.getAttribute("aria-expanded") !== "true";
  btn.setAttribute("aria-expanded", String(open));
  btn.setAttribute("aria-label", (open ? "Chiudi le azioni per " : "Altre azioni per ") + btn.dataset.name);
  if (panel) panel.hidden = !open;
});

// The shopping view: tap an item to put it in the cart. The cart is kept on this
// phone only, and "Fine spesa" marks what is in it as bought.
(function () {
  var root = document.querySelector("[data-shop]");
  if (!root) return;
  var KEY = "hermes.cart";
  var rows = Array.prototype.slice.call(root.querySelectorAll("[data-item]"));
  var todoList = root.querySelector("[data-todo]");
  var cartList = root.querySelector("[data-cart]");
  var segs = root.querySelectorAll(".segs i");
  var present = rows.map(function (li) { return li.dataset.item; });

  var taken = [];
  try { taken = JSON.parse(localStorage.getItem(KEY)) || []; } catch (err) { taken = []; }
  // Forget what someone else already bought or removed.
  taken = taken.filter(function (id) { return present.indexOf(id) >= 0; });

  function save() {
    try { localStorage.setItem(KEY, JSON.stringify(taken)); } catch (err) { /* private mode */ }
  }

  function render() {
    rows.forEach(function (li) {
      var done = taken.indexOf(li.dataset.item) >= 0;
      li.querySelector("button").setAttribute("aria-pressed", String(done));
      (done ? cartList : todoList).appendChild(li);
    });
    var todo = rows.length - taken.length;
    root.querySelector("[data-progress]").textContent = taken.length + " di " + rows.length;
    segs.forEach(function (s, i) { s.classList.toggle("on", i < taken.length); });
    root.querySelector("[data-todo-section]").hidden = todo === 0;
    root.querySelector("[data-cart-section]").hidden = taken.length === 0;
    root.querySelector("[data-all-done]").hidden = !(todo === 0 && taken.length > 0);
  }

  root.addEventListener("click", function (e) {
    var btn = e.target.closest(".take");
    if (!btn) return;
    var id = btn.closest("[data-item]").dataset.item;
    var i = taken.indexOf(id);
    if (i >= 0) taken.splice(i, 1); else taken.push(id);
    save();
    render();
  });

  var form = root.querySelector("[data-finish]");
  form.addEventListener("submit", function () {
    taken.forEach(function (id) {
      var input = document.createElement("input");
      input.type = "hidden";
      input.name = "id";
      input.value = id;
      form.appendChild(input);
    });
    try { localStorage.removeItem(KEY); } catch (err) { /* private mode */ }
  });

  // Back from another page: the cart is read again.
  window.addEventListener("pageshow", function (e) { if (e.persisted) location.reload(); });
  render();
})();
