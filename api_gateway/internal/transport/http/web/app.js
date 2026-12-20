const byId = (id) => document.getElementById(id);
let user = byId("user").value;
let timer;
let revision = 0;
const statuses = {
  NEW: "В обработке",
  FINISHED: "Оплачен",
  CANCELLED: "Отменён",
};
const reasons = {
  ACCOUNT_NOT_FOUND: "Счёт не открыт",
  INSUFFICIENT_FUNDS: "Недостаточно средств",
  ACCOUNT_EXISTS: "Счёт уже открыт",
  BALANCE_OVERFLOW: "Превышен лимит баланса",
  VALIDATION_ERROR: "Проверьте сумму и описание",
  ORDER_NOT_FOUND: "Заказ не найден",
};
const money = (amount) =>
  (amount / 100).toLocaleString("ru-RU", {
    style: "currency",
    currency: "RUB",
  });
function kopecks(value) {
  const text = value.trim().replace(",", ".").replaceAll(" ", "");
  if (!/^\d+(\.\d{1,2})?$/.test(text))
    throw Error("Укажите сумму с точностью до копейки");
  const [rub, frac = ""] = text.split(".");
  const amount = Number(rub + frac.padEnd(2, "0"));
  if (!Number.isSafeInteger(amount) || amount < 1)
    throw Error("Проверьте сумму");
  return amount;
}
function notice(text, error = false) {
  byId("message").textContent = text;
  byId("message").classList.toggle("error", error);
}
async function api(path, body) {
  const response = await fetch("/api/v1/" + path, {
    method: body === undefined ? "GET" : "POST",
    headers: { "X-User-ID": user, "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });
  const data = await response.json();
  if (!response.ok) {
    if (path === "accounts/balance" && response.status === 404) return null;
    throw Error(
      reasons[data.error.code] || "Сервис недоступен. Обновите данные.",
    );
  }
  return data;
}
async function showOrder(id) {
  const owner = user;
  try {
    const order = await api("orders/" + id);
    if (owner !== user) return;
    byId("info").textContent = [
      order.description,
      money(order.amount),
      statuses[order.status],
      reasons[order.reason],
      order.id,
    ]
      .filter(Boolean)
      .join("\n");
    byId("details").showModal();
  } catch (err) {
    notice(err.message, true);
  }
}
function renderOrders(orders) {
  const list = byId("orders");
  list.replaceChildren();
  if (!orders.length) list.textContent = "Здесь появится ваш первый заказ";
  for (const order of orders) {
    const row = document.createElement("button");
    row.className = "row";
    row.innerHTML = "<span></span><span></span><span></span>";
    const [title, total, state] = row.children;
    title.textContent = order.description;
    const date = document.createElement("small");
    date.textContent =
      new Date(order.created_at).toLocaleString("ru-RU") +
      " · " +
      (reasons[order.reason] || order.id.slice(0, 8));
    title.append(date);
    total.textContent = money(order.amount);
    state.className = "status " + order.status;
    state.textContent = statuses[order.status];
    row.onclick = () => showOrder(order.id);
    list.append(row);
  }
}
async function refresh() {
  clearTimeout(timer);
  const current = ++revision;
  try {
    const orders = await api("orders");
    if (current !== revision) return;
    renderOrders(orders);
    if (orders.some((order) => order.status === "NEW"))
      timer = setTimeout(refresh, 900);
    const account = await api("accounts/balance");
    if (current !== revision) return;
    byId("balance").textContent = account
      ? money(account.balance)
      : "Счёт не открыт";
    byId("create").hidden = !!account;
    byId("topup").hidden = !account;
  } catch (err) {
    if (current === revision) notice(err.message, true);
  }
}
async function submit(button, action, message) {
  const owner = user;
  button.disabled = true;
  try {
    await action();
    if (owner === user) {
      notice(message);
      await refresh();
    }
  } catch (err) {
    if (owner === user) notice(err.message, true);
  } finally {
    button.disabled = false;
  }
}
byId("switch").onsubmit = (event) => {
  event.preventDefault();
  user = byId("user").value;
  byId("owner").textContent = user;
  byId("balance").textContent = "Загрузка…";
  byId("create").hidden = byId("topup").hidden = true;
  byId("orders").replaceChildren();
  byId("topup").reset();
  byId("order").reset();
  notice("");
  refresh();
};
byId("create").onclick = (event) =>
  submit(event.currentTarget, () => api("accounts", {}), "Счёт открыт");
byId("topup").onsubmit = (event) => {
  event.preventDefault();
  submit(
    event.submitter,
    () =>
      api("accounts/top-up", { amount: kopecks(event.target.amount.value) }),
    "Счёт пополнен",
  );
};
byId("order").onsubmit = (event) => {
  event.preventDefault();
  submit(
    event.submitter,
    () =>
      api("orders", {
        amount: kopecks(event.target.amount.value),
        description: event.target.description.value,
      }),
    "Заказ создан. Статус обновится автоматически.",
  );
};
byId("refresh").onclick = () => {
  notice("");
  refresh();
};
byId("owner").textContent = user;
refresh();
