const state = {
  defaultKey: "KUNCI-RAHASIA-PDP-2026",
  activeKey: "KUNCI-RAHASIA-PDP-2026",
  records: [],
  viewMode: "both",
  search: "",
};

const el = (id) => document.getElementById(id);

function escapeHtml(str) {
  return String(str ?? "")
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;")
    .replaceAll("'", "&#39;");
}

function showToast(message, isError = false) {
  const toast = el("toast");
  toast.textContent = message;
  toast.classList.toggle("toast-error", isError);
  toast.classList.remove("hidden");
  clearTimeout(showToast._timer);
  showToast._timer = setTimeout(() => toast.classList.add("hidden"), 3200);
}

async function apiFetch(url, options = {}) {
  const headers = {
    "Content-Type": "application/json",
    "X-Encryption-Key": state.activeKey,
    ...(options.headers || {}),
  };
  const res = await fetch(url, { ...options, headers });
  const data = await res.json().catch(() => ({}));
  if (!res.ok) {
    throw new Error(data.error || `HTTP ${res.status}`);
  }
  return data;
}

async function checkHealth() {
  const badge = el("dbStatusBadge");
  try {
    const data = await apiFetch("/api/health");
    state.defaultKey = data.default_key || state.defaultKey;
    if (!el("activeKeyInput").value) {
      state.activeKey = state.defaultKey;
      el("activeKeyInput").value = state.activeKey;
    }
    badge.textContent = `MySQL Connected: ${data.database}`;
    badge.className = "badge badge-ok";
  } catch (err) {
    badge.textContent = `MySQL Error: ${err.message}`;
    badge.className = "badge badge-err";
  }
}

async function loadRecords() {
  try {
    const data = await apiFetch("/api/records");
    state.records = data.records || [];
    updateStats();
    renderTable();
  } catch (err) {
    el("recordsTbody").innerHTML = `<tr><td colspan="6" class="empty-cell">Gagal memuat data: ${escapeHtml(err.message)}</td></tr>`;
    showToast(err.message, true);
  }
}

function updateStats() {
  const total = state.records.length;
  const spesifik = state.records.filter((r) => r.plaintext.kategori_data === "Spesifik").length;
  const umum = total - spesifik;
  el("statTotal").textContent = total;
  el("statUmum").textContent = umum;
  el("statSpesifik").textContent = spesifik;

  const hasInvalid = state.records.some((r) => !r.key_valid);
  el("keyWarningBanner").classList.toggle("hidden", !hasInvalid);
}

function renderField(plainVal, cipherVal, sub = false) {
  const mode = state.viewMode;
  const plainClass = sub ? "plain-sub" : "plain-val";
  let html = "";
  if (mode === "plaintext" || mode === "both") {
    html += `<div class="${plainClass}">${escapeHtml(plainVal)}</div>`;
  }
  if (mode === "ciphertext" || mode === "both") {
    html += `<code class="cipher-val mono"><span class="cipher-label">HEX:</span>${escapeHtml(cipherVal)}</code>`;
  }
  return html;
}

function renderTable() {
  const tbody = el("recordsTbody");
  const q = state.search.trim().toLowerCase();
  const filtered = state.records.filter((r) => {
    if (!q) return true;
    const p = r.plaintext;
    const c = r.ciphertext;
    return [p.nama_lengkap, p.nik, p.email, p.no_hp, p.alamat, p.catatan_sensitif, c.nik, c.nama_lengkap]
      .some((v) => String(v || "").toLowerCase().includes(q));
  });

  if (filtered.length === 0) {
    tbody.innerHTML = `<tr><td colspan="6" class="empty-cell">Belum ada data yang cocok. Klik <strong>+ Tambah Data</strong> atau <strong>+ Tambah Sample PDP</strong>.</td></tr>`;
    return;
  }

  tbody.innerHTML = filtered
    .map((item) => {
      const p = item.plaintext;
      const c = item.ciphertext;
      const pillClass = p.kategori_data === "Spesifik" ? "pill-spesifik" : "pill-umum";
      return `
        <tr>
          <td class="mono">#${item.id}</td>
          <td><span class="pill ${pillClass}">${escapeHtml(p.kategori_data)}</span></td>
          <td>
            <div class="field-pair">${renderField(p.nama_lengkap, c.nama_lengkap)}</div>
            <div class="field-pair">${renderField("NIK: " + p.nik, c.nik, true)}</div>
          </td>
          <td>
            <div class="field-pair">${renderField(p.email, c.email)}</div>
            <div class="field-pair">${renderField(p.no_hp, c.no_hp, true)}</div>
          </td>
          <td>
            <div class="field-pair">${renderField(p.alamat, c.alamat, true)}</div>
            <div class="field-pair">${renderField("Catatan: " + p.catatan_sensitif, c.catatan_sensitif, true)}</div>
          </td>
          <td>
            <div class="action-stack">
              <div class="action-row">
                <button type="button" class="btn btn-sm btn-ghost" onclick="editRecord(${item.id})">Edit</button>
                <button type="button" class="btn btn-sm btn-danger" onclick="deleteRecord(${item.id})">Hapus</button>
              </div>
              <button type="button" class="btn btn-sm btn-secondary" onclick="inspectXOR(${item.id})">Inspect XOR (NIK)</button>
            </div>
          </td>
        </tr>
      `;
    })
    .join("");
}

function openModal(record = null) {
  el("recordModal").classList.remove("hidden");
  if (record) {
    el("modalTitle").textContent = `Edit Data Pribadi #${record.id}`;
    el("recordId").value = record.id;
    el("namaLengkap").value = record.plaintext.nama_lengkap;
    el("nik").value = record.plaintext.nik;
    el("email").value = record.plaintext.email;
    el("noHp").value = record.plaintext.no_hp;
    el("alamat").value = record.plaintext.alamat;
    el("kategoriData").value = record.plaintext.kategori_data;
    el("catatanSensitif").value = record.plaintext.catatan_sensitif;
  } else {
    el("modalTitle").textContent = "Tambah Data Pribadi (Enkripsi Stream XOR)";
    el("recordForm").reset();
    el("recordId").value = "";
  }
  updateLivePreview();
}

function closeModal() {
  el("recordModal").classList.add("hidden");
}

function xorHexClientPreview(text, key) {
  if (!text || !key) return "-";
  const enc = new TextEncoder();
  const dataBytes = enc.encode(text);
  const keyBytes = enc.encode(key);
  let out = "";
  for (let i = 0; i < dataBytes.length; i++) {
    const b = dataBytes[i] ^ keyBytes[i % keyBytes.length];
    out += b.toString(16).padStart(2, "0");
  }
  return out;
}

function updateLivePreview() {
  const nik = el("nik").value;
  el("liveXorPreview").textContent = xorHexClientPreview(nik, state.activeKey);
}

window.editRecord = function (id) {
  const rec = state.records.find((r) => r.id === id);
  if (rec) openModal(rec);
};

window.deleteRecord = async function (id) {
  if (!confirm(`Hapus permanen data #${id} dari MySQL?`)) return;
  try {
    const res = await apiFetch(`/api/records/${id}`, { method: "DELETE" });
    showToast(res.message);
    await loadRecords();
  } catch (err) {
    showToast(err.message, true);
  }
};

window.inspectXOR = async function (id) {
  const rec = state.records.find((r) => r.id === id);
  if (!rec) return;
  switchTab("simulator");
  el("simMode").value = "encrypt";
  el("simText").value = rec.plaintext.nik;
  el("simKey").value = state.activeKey;
  await runXorTrace();
};

function switchTab(name) {
  document.querySelectorAll(".tab-btn").forEach((b) => b.classList.toggle("active", b.dataset.tab === name));
  document.querySelectorAll(".tab-panel").forEach((p) => p.classList.toggle("active", p.id === `tab-${name}`));
}

async function runXorTrace() {
  const text = el("simText").value;
  const key = el("simKey").value;
  const mode = el("simMode").value;
  try {
    const data = await apiFetch("/api/xor/trace", {
      method: "POST",
      body: JSON.stringify({ text, key, mode }),
    });
    el("simResultBox").classList.remove("hidden");
    el("simOutputValue").textContent = data.output;
    el("simTraceTbody").innerHTML = (data.steps || [])
      .map(
        (s) => `
        <tr>
          <td>${s.index}</td>
          <td>${escapeHtml(s.input_char)}</td>
          <td>${s.input_dec}</td>
          <td>${s.input_bin}</td>
          <td>${escapeHtml(s.key_char)}</td>
          <td>${s.key_bin}</td>
          <td><strong>${s.output_bin}</strong></td>
          <td>${s.output_dec}</td>
          <td>${s.output_hex}</td>
          <td>${escapeHtml(s.output_char)}</td>
        </tr>`
      )
      .join("");
  } catch (err) {
    showToast(err.message, true);
  }
}

document.addEventListener("DOMContentLoaded", async () => {
  await checkHealth();
  await loadRecords();

  document.querySelectorAll(".tab-btn").forEach((btn) => {
    btn.addEventListener("click", () => switchTab(btn.dataset.tab));
  });

  el("applyKeyBtn").addEventListener("click", async () => {
    const val = el("activeKeyInput").value;
    if (!val) {
      showToast("Kunci enkripsi tidak boleh kosong", true);
      return;
    }
    state.activeKey = val;
    await loadRecords();
    showToast("Kunci aktif diperbarui & data didekripsi ulang");
  });

  el("resetKeyBtn").addEventListener("click", async () => {
    state.activeKey = state.defaultKey;
    el("activeKeyInput").value = state.defaultKey;
    await loadRecords();
    showToast("Kunci dikembalikan ke default");
  });

  el("viewModeSelect").addEventListener("change", (e) => {
    state.viewMode = e.target.value;
    renderTable();
  });

  el("searchInput").addEventListener("input", (e) => {
    state.search = e.target.value;
    renderTable();
  });

  el("openCreateBtn").addEventListener("click", () => openModal(null));
  el("closeModalBtn").addEventListener("click", closeModal);
  el("cancelModalBtn").addEventListener("click", closeModal);
  el("modalBackdrop").addEventListener("click", closeModal);
  el("nik").addEventListener("input", updateLivePreview);
  el("refreshBtn").addEventListener("click", loadRecords);

  el("seedBtn").addEventListener("click", async () => {
    try {
      const res = await apiFetch("/api/seed", { method: "POST" });
      showToast(`${res.inserted} data sample ditambahkan`);
      await loadRecords();
    } catch (err) {
      showToast(err.message, true);
    }
  });

  el("recordForm").addEventListener("submit", async (e) => {
    e.preventDefault();
    const id = el("recordId").value;
    const payload = {
      nama_lengkap: el("namaLengkap").value,
      nik: el("nik").value,
      email: el("email").value,
      no_hp: el("noHp").value,
      alamat: el("alamat").value,
      kategori_data: el("kategoriData").value,
      catatan_sensitif: el("catatanSensitif").value,
    };

    try {
      const url = id ? `/api/records/${id}` : "/api/records";
      const method = id ? "PUT" : "POST";
      const res = await apiFetch(url, { method, body: JSON.stringify(payload) });
      closeModal();
      showToast(res.message);
      await loadRecords();
    } catch (err) {
      showToast(err.message, true);
    }
  });

  el("simForm").addEventListener("submit", async (e) => {
    e.preventDefault();
    await runXorTrace();
  });

  el("presetSlideBtn").addEventListener("click", async () => {
    el("simMode").value = "encrypt";
    el("simText").value = "HELLO";
    el("simKey").value = "XMCKL";
    await runXorTrace();
  });

  el("swapSimBtn").addEventListener("click", async () => {
    const out = el("simOutputValue").textContent;
    if (!out) return;
    el("simText").value = out;
    el("simMode").value = el("simMode").value === "encrypt" ? "decrypt" : "encrypt";
    await runXorTrace();
  });
});
