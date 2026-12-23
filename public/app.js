const STORAGE_KEY = "pricetracker_api_key";
const statusEl = document.getElementById("status");
const gridEl = document.getElementById("grid");
const formEl = document.getElementById("trackForm");
const urlInput = document.getElementById("urlInput");
const submitBtn = document.getElementById("submitBtn");

function getApiKey(forcePrompt = false) {
  let key = localStorage.getItem(STORAGE_KEY);

  if (!key || forcePrompt) {
    const input = prompt("請輸入 API Key（測試用：demo-key 或 guest-key）：");

    if (input && input.trim()) {
      key = input.trim();
      localStorage.setItem(STORAGE_KEY, key);
    }
  }
  return key || "";
}

async function apiFetch(url, options = {}) {
  const apiKey = getApiKey();
  const res = await fetch(url, {
    ...options,
    headers: {
      ...(options.headers || {}),
      "X-API-Key": apiKey,
    },
  });

  if (res.status === 401) {
    localStorage.removeItem(STORAGE_KEY);
    throw new Error("驗證失敗（401），請點右上角重新輸入");
  }
  return res;
}

async function loadList() {
  statusEl.textContent = "";

  try {
    const res = await apiFetch("/api/list");
    const data = await res.json();

    if (!res.ok) throw new Error(data.error || "讀取失敗");
    render(data);
  } catch (err) {
    gridEl.innerHTML = "";
    statusEl.textContent = err.message;
  }
}

function render(products) {
  gridEl.innerHTML = "";

  if (!products || products.length === 0) {
    gridEl.textContent = "目前沒有追蹤中的商品";
    return;
  }

  products.forEach((p) => {
    const isDelisted = Boolean(p.is_delisted);
    const isSale = !isDelisted && p.current_price < p.origin_price;
    const card = document.createElement("div");
    card.className = isDelisted ? "card delisted" : "card";

    const spaceIdx = p.name.indexOf(" ");
    const category = spaceIdx !== -1 ? p.name.slice(0, spaceIdx) : "";
    const title = spaceIdx !== -1 ? p.name.slice(spaceIdx + 1) : p.name;

    card.innerHTML = `
      <a target="_blank" rel="noopener noreferrer">
        <div class="imgWrap">
          <img/>
          ${isDelisted ? `<span class="delistedBadge">已下架</span>` : ""}
        </div>
        <div class="sourceAndCategory">
          <span class="source"></span>
          ${category ? `<span class="category"></span>` : ""}
        </div>
        <h2></h2>
        <div>
          <div id="price" class="${isSale ? "onSale" : ""}"></div>
          ${isSale ? `<span class="origin"></span>` : ""}
        </div>
      </a>
      <button type="button" class="delBtn">
        <span class="material-symbols-outlined">
          delete
        </span>
      </button>
    `;

    const img = card.querySelector("img");
    img.src = p.image_url;
    img.alt = title;

    card.querySelector("h2").textContent = title;
    card.querySelector(".source").textContent = p.source.toUpperCase();

    if (category) {
      card.querySelector(".category").textContent = category;
    }

    const link = card.querySelector("a");
    link.href = p.target_url;

    card.querySelector("#price").textContent = `NT$ ${p.current_price}`;
    if (isSale) {
      card.querySelector(".origin").textContent = `NT$ ${p.origin_price}`;
    }

    const delBtn = card.querySelector(".delBtn");
    delBtn.addEventListener("click", () => {
      deleteItem(p.source, p.product_code, delBtn);
    });

    gridEl.appendChild(card);
  });
}

formEl.addEventListener("submit", async (e) => {
  e.preventDefault();

  const targetURL = urlInput.value.trim();
  if (!targetURL) return;

  statusEl.textContent = "";
  submitBtn.disabled = true;
  urlInput.blur();

  try {
    const res = await apiFetch("/api/track", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ target_url: targetURL }),
    });

    const data = await res.json();

    if (!res.ok) throw new Error(data.error || "新增失敗");
    urlInput.value = "";

    await loadList();
  } catch (err) {
    statusEl.textContent = err.message;
    urlInput.value = "";
  } finally {
    submitBtn.disabled = false;
  }
});

async function deleteItem(source, productCode, btn) {
  statusEl.textContent = "";
  btn.disabled = true;

  try {
    const res = await apiFetch(
      `/api/products/${encodeURIComponent(source)}/${encodeURIComponent(productCode)}`,
      { method: "DELETE" }
    );

    if (!res.ok && res.status !== 204) {
      const data = await res.json().catch(() => ({}));
      throw new Error(data.error || "刪除失敗");
    }

    await loadList();
  } catch (err) {
    statusEl.textContent = err.message;
  } finally {
    btn.disabled = false;
  }
}

document.getElementById("changeKeyBtn").addEventListener("click", () => {
  getApiKey(true);
  loadList();
});

loadList();

document.querySelectorAll(".sample-btn").forEach((btn) => {
  btn.addEventListener("click", () => {
    const input = document.getElementById("urlInput");
    input.value = btn.dataset.url;
    input.focus();
  });
});