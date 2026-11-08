const $ = (selector) => document.querySelector(selector);
const labels = { herb: "云岭采药", meditate: "松下打坐", combat: "秘境历练" };
const itemLabels = { herb: "灵草", pill: "聚气丹", core: "妖丹" };
const marketDrafts = new Map();
let listingSignature = "";
let busy = false;
let refreshing = false;
let toastTimer;

function message(text, error = false) {
  const toast = $("#toast");
  toast.textContent = text;
  toast.classList.toggle("error", error);
  toast.hidden = false;
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => { toast.hidden = true; }, 4200);
}

async function api(path, options = {}) {
  const response = await fetch(path, {
    credentials: "same-origin",
    headers: options.body ? { "Content-Type": "application/json" } : {},
    ...options,
  });
  if (!response.ok) {
    let text = "请求失败，请稍后重试";
    try { text = (await response.json()).error || text; } catch (_) { /* Keep fallback. */ }
    const error = new Error(text);
    error.status = response.status;
    throw error;
  }
  return response.status === 204 ? null : response.json();
}

function levelProgress(xp, level) {
  let completed = 0;
  for (let i = 1; i < level; i++) completed += i * 100;
  const current = xp - completed;
  const needed = level * 100;
  return { current, needed };
}

function element(tag, className, text) {
  const node = document.createElement(tag);
  if (className) node.className = className;
  if (text !== undefined) node.textContent = text;
  return node;
}

function renderListings(snapshot) {
  const listings = [...snapshot.listings].sort((a, b) => a.id.localeCompare(b.id));
  const signature = JSON.stringify([listings, [...snapshot.my_listings].sort()]);
  if (signature === listingSignature) return;
  listingSignature = signature;
  const list = $("#listing-list");
  list.replaceChildren();
  $("#listing-count").textContent = `${listings.length} 笔`;
  if (listings.length === 0) {
    list.append(element("p", "empty-state", "仙市尚无挂单。成为第一位摊主吧。"));
    return;
  }
  const mine = new Set(snapshot.my_listings);
  for (const listing of listings) {
    const row = element("div", "listing");
    const title = element("div", "listing-title", `${itemLabels[listing.item] || listing.item} ×${listing.quantity}`);
    title.append(element("span", "listing-seller", `摊主 · ${listing.seller_name}`));
    const price = element("div", "listing-price", "每件灵石");
    price.append(element("strong", "", String(listing.price)));
    const actions = element("div", "listing-actions");
    if (mine.has(listing.id)) {
      const cancel = element("button", "cancel", "撤销挂单");
      cancel.type = "button";
      cancel.addEventListener("click", () => mutate("/api/cancel", { id: listing.id }, "挂单已撤销"));
      actions.append(cancel);
    } else {
      const quantity = element("input");
      quantity.type = "number";
      quantity.min = "1";
      quantity.max = String(listing.quantity);
      quantity.value = String(Math.min(marketDrafts.get(listing.id) || 1, listing.quantity));
      quantity.setAttribute("aria-label", `购买 ${itemLabels[listing.item] || listing.item} 的数量`);
      quantity.addEventListener("input", () => marketDrafts.set(listing.id, Number(quantity.value)));
      const buy = element("button", "", "购买");
      buy.type = "button";
      buy.addEventListener("click", () => {
        const amount = Number(quantity.value);
        if (!Number.isInteger(amount) || amount < 1 || amount > listing.quantity) {
          message("请输入有效购买数量", true);
          return;
        }
        mutate("/api/buy", { id: listing.id, quantity: amount }, "交易成功");
      });
      actions.append(quantity, buy);
    }
    row.append(title, price, actions);
    list.append(row);
  }
}

function render(snapshot) {
  const p = snapshot.player;
  $("#profile-name").textContent = p.name;
  $("#realm").textContent = `炼气 ${p.level} 层`;
  $("#herb-xp").textContent = p.herb_xp.toLocaleString("zh-CN");
  for (const key of ["stones", "herbs", "pills", "cores"]) {
    const quantity = p[key];
    $("#" + key).textContent = quantity.toLocaleString("zh-CN");
    $("#" + key).closest("li").hidden = quantity <= 0;
  }
  const progress = levelProgress(p.xp, p.level);
  $("#xp-label").textContent = `${progress.current} / ${progress.needed}`;
  $("#xp-fill").style.width = `${Math.min(100, Math.max(0, progress.current / progress.needed * 100))}%`;
  $("#xp-progress").setAttribute("aria-valuenow", String(progress.current));
  $("#xp-progress").setAttribute("aria-valuemax", String(progress.needed));
  $("#active-status").textContent = p.activity ? `正在${labels[p.activity]}` : "尚未开始修行";
  $("#next-tick").textContent = p.activity ? `· ${p.seconds_to_next} 秒后结算` : "";
  for (const card of document.querySelectorAll("[data-card]")) {
    const active = card.dataset.card === p.activity;
    card.classList.toggle("active", active);
    const button = card.querySelector("button");
    button.disabled = active;
    button.firstChild.textContent = active ? "修行中 " : ({ herb: "开始采药 ", meditate: "开始打坐 ", combat: "进入秘境 " })[card.dataset.card];
  }
  const events = $("#event-list");
  events.replaceChildren(...p.events.map((entry) => element("li", "", entry)));
  renderListings(snapshot);
  $("#onboarding").hidden = true;
  $("#top").hidden = false;
}

async function refresh() {
  if (refreshing || busy) return;
  refreshing = true;
  try {
    render(await api("/api/session"));
  } catch (error) {
    if (error.status === 401) {
      $("#onboarding").hidden = false;
      $("#top").hidden = true;
    } else {
      message(error.message, true);
    }
  } finally {
    refreshing = false;
  }
}

async function mutate(path, payload, success) {
  if (busy) return;
  busy = true;
  try {
    await api(path, { method: "POST", body: JSON.stringify(payload) });
    message(success);
  } catch (error) {
    message(error.message, true);
  } finally {
    busy = false;
    await refresh();
  }
}

$("#create-form").addEventListener("submit", async (event) => {
  event.preventDefault();
  if (busy) return;
  const name = $("#player-name").value.trim();
  busy = true;
  try {
    await api("/api/create", { method: "POST", body: JSON.stringify({ name }) });
    message("道号已立，欢迎踏入仙途");
  } catch (error) {
    message(error.message, true);
  } finally {
    busy = false;
    await refresh();
  }
});

for (const button of document.querySelectorAll("[data-activity]")) {
  button.addEventListener("click", () => mutate("/api/activity", { activity: button.dataset.activity }, `已开始${labels[button.dataset.activity]}`));
}
$("#craft-pill").addEventListener("click", () => mutate("/api/craft", {}, "聚气丹炼成"));
$("#use-pill").addEventListener("click", () => mutate("/api/use", {}, "服用聚气丹，修为提升"));
$("#sell-form").addEventListener("submit", (event) => {
  event.preventDefault();
  const item = $("#sell-item").value;
  const quantity = Number($("#sell-quantity").value);
  const price = Number($("#sell-price").value);
  if (!Number.isInteger(quantity) || !Number.isInteger(price) || quantity < 1 || price < 1) {
    message("请输入有效的数量和单价", true);
    return;
  }
  mutate("/api/listings", { item, quantity, price }, "物品已上架仙市");
});

refresh();
setInterval(refresh, 2000);
