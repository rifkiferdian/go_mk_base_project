document.querySelectorAll(".report-period-input").forEach(input => {
  input.title = "Klik untuk memilih bulan dan tahun";
  const selection = input.form?.querySelector("[data-period-selection]");
  const updateSelection = () => {
    if (!selection) return;
    const match = /^(\d{4})-(\d{2})$/.exec(input.value);
    if (!match || Number(match[2]) < 1 || Number(match[2]) > 12) {
      selection.textContent = "Pilih bulan laporan";
      return;
    }
    const months = ["Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"];
    selection.textContent = `Bulan dipilih: ${months[Number(match[2]) - 1]} ${match[1]}`;
  };
  input.addEventListener("input", updateSelection);
  input.addEventListener("change", updateSelection);
  updateSelection();
  input.addEventListener("click", () => {
    if (typeof input.showPicker !== "function") return;
    try {
      input.showPicker();
    } catch {
      // Keep native month entry available when the browser blocks the picker.
    }
  });
});

document.querySelectorAll("[data-history-back]").forEach(link => {
  link.addEventListener("click", event => {
    if (event.button !== 0 || event.ctrlKey || event.metaKey || event.shiftKey || event.altKey) return;
    if (!document.referrer || window.history.length <= 1) return;
    const previous = new URL(document.referrer);
    if (previous.origin !== window.location.origin) return;
    event.preventDefault();
    window.history.back();
  });
});

document.querySelectorAll("[data-general-month-link]").forEach(link => {
  link.addEventListener("click", () => {
    const detail = document.getElementById(link.hash.slice(1));
    if (detail) detail.open = true;
  });
});

document.querySelectorAll("[data-question-group-filter]").forEach((filter) => {
  const search = filter.querySelector("[data-group-search]");
  const status = filter.querySelector("[data-group-status]");
  const cards = [...document.querySelectorAll("[data-question-group-card]")];
  const apply = () => {
    const query = search.value.trim().toLocaleLowerCase("id");
    let visible = 0;
    cards.forEach((card) => {
      const matches = card.dataset.search.toLocaleLowerCase("id").includes(query) &&
        (!status.value || card.dataset.status.split(", ").includes(status.value));
      card.hidden = !matches;
      card.classList.toggle("hidden", !matches);
      if (matches) visible++;
    });
    filter.querySelector("[data-group-count]").textContent = visible + " kelompok";
    document.querySelector("[data-group-empty]").hidden = visible !== 0;
  };
  search.addEventListener("input", apply);
  status.addEventListener("change", apply);
  apply();
});

document.querySelectorAll("[data-hrd-bulk]").forEach(form => {
  const boxes = [...form.querySelectorAll('[name="employee_ids"]')];
  const update = () => {
    form.querySelector("[data-hrd-selected]").textContent = boxes.filter(box => box.checked).length + " karyawan dipilih";
  };
  form.querySelector("[data-hrd-select-visible]").addEventListener("click", () => {
    boxes.filter(box => box.getClientRects().length > 0).forEach(box => box.checked = true);
    update();
  });
  form.querySelector("[data-hrd-deselect]").addEventListener("click", () => {
    boxes.forEach(box => box.checked = false);
    update();
  });
  boxes.forEach(box => box.addEventListener("change", update));
  form.addEventListener("submit", event => {
    if (!boxes.some(box => box.checked)) {
      event.preventDefault();
      form.querySelector("[data-hrd-selected]").textContent = "Pilih minimal satu karyawan.";
    }
  });
});

document.querySelectorAll("[data-hrd-employee]").forEach(select => {
  const options = [...select.options].filter(option => option.value);
  const wrapper = document.createElement("div");
  wrapper.className = "relative mt-2";
  wrapper.innerHTML = `<div class="relative"><i class="fa-solid fa-magnifying-glass pointer-events-none absolute left-4 top-1/2 -translate-y-1/2 text-sm text-slate-400" aria-hidden="true"></i><input data-employee-search type="text" autocomplete="off" role="combobox" aria-label="Cari karyawan berdasarkan NIK, nama, atau jabatan" aria-autocomplete="list" aria-expanded="false" aria-controls="hrdEmployeeResults" required placeholder="Cari NIK, nama, atau jabatan karyawan..." class="w-full rounded-xl border border-slate-200 bg-white py-3 pl-10 pr-10 text-sm font-normal outline-none transition focus:border-orange-400 focus:ring-4 focus:ring-orange-100"><button data-employee-clear type="button" aria-label="Hapus pilihan karyawan" class="absolute right-2 top-1/2 hidden size-8 -translate-y-1/2 place-items-center rounded-lg text-slate-400 hover:bg-slate-100"><i class="fa-solid fa-xmark" aria-hidden="true"></i></button></div><div id="hrdEmployeeResults" role="listbox" aria-label="Hasil pencarian karyawan" class="absolute z-40 mt-2 hidden max-h-72 w-full overflow-y-auto rounded-xl border border-slate-200 bg-white p-1.5 shadow-xl shadow-slate-900/10"></div>`;
  select.before(wrapper);
  select.required = false;
  select.hidden = true;
  const input = wrapper.querySelector("[data-employee-search]");
  const clear = wrapper.querySelector("[data-employee-clear]");
  const list = wrapper.querySelector('[role="listbox"]');
  let matches = [], active = -1;
  const close = () => {
    list.classList.add("hidden");
    input.setAttribute("aria-expanded", "false");
    input.removeAttribute("aria-activedescendant");
    active = -1;
  };
  const choose = option => {
    select.value = option.value;
    input.value = option.textContent.trim();
    input.setCustomValidity("");
    clear.classList.remove("hidden");
    clear.classList.add("grid");
    select.dispatchEvent(new Event("change", { bubbles: true }));
    close();
  };
  const render = () => {
    const query = input.value.trim().toLocaleLowerCase("id");
    matches = options.filter(option => option.textContent.toLocaleLowerCase("id").includes(query)).slice(0, 50);
    list.replaceChildren();
    matches.forEach((option, i) => {
      const button = document.createElement("button");
      button.type = "button";
      button.id = `hrdEmployeeOption${i}`;
      button.setAttribute("role", "option");
      button.setAttribute("aria-selected", String(i === active));
      button.className = "flex w-full items-center gap-3 rounded-lg px-3 py-3 text-left text-xs font-normal text-slate-700 hover:bg-orange-50 hover:text-orange-700";
      button.innerHTML = '<span class="grid size-8 shrink-0 place-items-center rounded-lg bg-orange-100 text-orange-700"><i class="fa-solid fa-user" aria-hidden="true"></i></span><span class="min-w-0 flex-1"><strong class="block"></strong><small class="mt-1 block text-[10px] text-slate-400">Staff aktif</small></span>';
      button.querySelector("strong").textContent = option.textContent.trim();
      button.addEventListener("mousedown", event => event.preventDefault());
      button.addEventListener("click", () => choose(option));
      list.append(button);
      if (i === active) {
        button.classList.add("bg-orange-50", "text-orange-700");
        input.setAttribute("aria-activedescendant", button.id);
        button.scrollIntoView({ block: "nearest" });
      }
    });
    if (!matches.length) {
      const empty = document.createElement("p");
      empty.className = "px-3 py-5 text-center text-xs font-normal text-slate-400";
      empty.textContent = "Karyawan tidak ditemukan.";
      list.append(empty);
    }
    list.classList.remove("hidden");
    input.setAttribute("aria-expanded", "true");
  };
  const reset = () => {
    select.value = "";
    input.setCustomValidity("Pilih karyawan dari hasil pencarian.");
    clear.classList.add("hidden");
    clear.classList.remove("grid");
    input.removeAttribute("aria-activedescendant");
    active = -1;
    select.dispatchEvent(new Event("change", { bubbles: true }));
  };
  input.addEventListener("focus", render);
  input.addEventListener("input", () => { reset(); render(); });
  input.addEventListener("keydown", event => {
    if (["ArrowDown", "ArrowUp"].includes(event.key)) {
      event.preventDefault();
      if (list.classList.contains("hidden")) render();
      active = event.key === "ArrowDown" ? Math.min(active + 1, matches.length - 1) : Math.max(active - 1, 0);
      render();
    } else if (event.key === "Enter" && !list.classList.contains("hidden")) {
      event.preventDefault();
      if (active >= 0 && matches[active]) choose(matches[active]);
    } else if (event.key === "Escape" || event.key === "Tab") close();
  });
  clear.addEventListener("click", () => { input.value = ""; reset(); input.focus(); render(); });
  document.addEventListener("click", event => { if (!wrapper.contains(event.target)) close(); });
  const selected = select.selectedOptions[0];
  if (selected?.value) choose(selected);
});

document.querySelectorAll("[data-hrd-input]").forEach(form => {
  const rows = [...form.querySelectorAll("[data-hrd-category]")];
  const update = () => {
    const violations = rows.filter(row => {
      const selected = row.querySelector('input[type="radio"]:checked');
      return selected && selected.value !== "0";
    }).length;
    form.querySelector("[data-hrd-progress]").textContent = violations + " kategori pelanggaran";
  };
  rows.forEach(row => {
    row.addEventListener("change", update);
    row.querySelector("[data-hrd-clear]").addEventListener("click", () => {
      row.querySelector('input[type="radio"][value="0"]').checked = true;
      update();
    });
  });
  form.addEventListener("submit", event => {
    if (event.submitter?.value !== "final") return;
    const confirmation = form.querySelector('[name="review_confirmed"]');
    if (!confirmation.checked) {
      event.preventDefault();
      confirmation.scrollIntoView({ behavior: "smooth", block: "center" });
      confirmation.focus({preventScroll:true});
      confirmation.setCustomValidity("Konfirmasi bahwa pemeriksaan bulan ini sudah selesai.");
      confirmation.reportValidity();
    }
  });
  form.querySelector('[name="review_confirmed"]').addEventListener("change", event => event.target.setCustomValidity(""));
  update();
});

document.querySelectorAll("[data-password-toggle]").forEach((button) => {
  button.addEventListener("click", () => {
    const input = document.getElementById(button.dataset.target);
    if (!input) return;

    const visible = input.type === "text";
    input.type = visible ? "password" : "text";
    button.setAttribute("aria-pressed", String(!visible));
    button.setAttribute("aria-label", visible ? "Tampilkan password" : "Sembunyikan password");
    const icon = button.querySelector("[data-password-icon]");
    icon?.classList.toggle("fa-eye", visible);
    icon?.classList.toggle("fa-eye-slash", !visible);
  });
});

document.querySelectorAll('select[name="employment_status"]').forEach((select) => {
  const statuses = [
    ["daily_worker", "Harian Lepas (HL)"],
    ["post_retirement_daily_worker", "Harian Lepas Pasca Pensiun (HLPP)"],
  ];
  statuses.forEach(([value, label]) => {
    if (![...select.options].some((option) => option.value === value)) select.add(new Option(label, value));
  });
});

const employmentStatusLabels = {
  trainee: "Trainee",
  probation: "Probation",
  contract: "Kontrak",
  permanent: "Tetap",
  daily_worker: "HL",
  post_retirement_daily_worker: "HLPP",
};

document.querySelectorAll("[data-filter-row] [data-edit-employee]").forEach((button) => {
  const details = document.querySelector(`[data-employee-details] [data-employee-id="${button.dataset.id}"]`);
  const badge = button.closest("tr")?.querySelector("[data-employee-employment-status]");
  if (!badge || !details) return;
  const employmentStatus = details.dataset.employmentStatus ?? "";
  badge.textContent = (employmentStatusLabels[employmentStatus] ?? employmentStatus) || "Belum diisi";
});

const dashboardSidebar = document.getElementById("dashboardSidebar");
const sidebarBackdrop = document.getElementById("sidebarBackdrop");
const sidebarNavigation = document.getElementById("sidebarNavigation");
if (sidebarNavigation) {
  const scrollKey = "mksiaga.sidebar.scrollTop";
  try {
    const previous = Number(sessionStorage.getItem(scrollKey));
    if (Number.isFinite(previous) && previous > 0) {
      sidebarNavigation.scrollTop = previous;
      requestAnimationFrame(() => { sidebarNavigation.scrollTop = previous; });
    }
  } catch { /* Storage can be unavailable in private browsing. */ }
  const rememberSidebarPosition = () => {
    try { sessionStorage.setItem(scrollKey, String(sidebarNavigation.scrollTop)); } catch { /* Keep navigation usable without storage. */ }
  };
  sidebarNavigation.addEventListener("scroll", rememberSidebarPosition, { passive: true });
  sidebarNavigation.addEventListener("click", event => {
    if (event.target.closest("a[href]")) rememberSidebarPosition();
  });
  window.addEventListener("pagehide", rememberSidebarPosition);
}


function setSidebar(open) {
  if (!dashboardSidebar || !sidebarBackdrop) return;
  dashboardSidebar.classList.toggle("-translate-x-full", !open);
  sidebarBackdrop.classList.toggle("hidden", !open);
  document.body.classList.toggle("overflow-hidden", open && window.innerWidth < 1024);
}

document.getElementById("openSidebar")?.addEventListener("click", () => setSidebar(true));
document.getElementById("closeSidebar")?.addEventListener("click", () => setSidebar(false));
sidebarBackdrop?.addEventListener("click", () => setSidebar(false));

document.querySelectorAll("[data-sidebar-toggle]").forEach((button) => {
  button.addEventListener("click", () => {
    const parent = button.closest("[data-sidebar-parent]");
    const submenu = parent?.querySelector("[data-sidebar-submenu]");
    const chevron = button.querySelector("[data-sidebar-chevron]");
    const opening = submenu?.classList.contains("hidden") ?? false;
    submenu?.classList.toggle("hidden", !opening);
    chevron?.classList.toggle("rotate-180", opening);
    button.setAttribute("aria-expanded", String(opening));
  });
});

const toast = document.getElementById("dashboardToast");
let toastTimer;

function showDashboardToast(message) {
  if (!toast) return;
  toast.textContent = message;
  toast.classList.remove("hidden");
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => toast.classList.add("hidden"), 2600);
}

document.querySelectorAll("[data-demo-action]").forEach((button) => {
  button.addEventListener("click", () => showDashboardToast(button.dataset.demoAction));
});

const recordRows = [...document.querySelectorAll("[data-record]")];
const recordSearch = document.getElementById("recordSearch");
const recordCount = document.getElementById("recordCount");
const recordEmpty = document.getElementById("recordEmpty");
let activeRecordFilter = "Semua";

function filterRecords() {
  const query = recordSearch?.value.trim().toLowerCase() ?? "";
  let visible = 0;
  recordRows.forEach((row) => {
    const matchesFilter = activeRecordFilter === "Semua" || row.dataset.status === activeRecordFilter;
    const matchesSearch = (row.dataset.search ?? "").includes(query);
    const shown = matchesFilter && matchesSearch;
    row.classList.toggle("hidden", !shown);
    if (shown) visible += 1;
  });
  if (recordCount) recordCount.textContent = `${visible} catatan`;
  recordEmpty?.classList.toggle("hidden", visible !== 0);
}

recordSearch?.addEventListener("input", filterRecords);
document.querySelectorAll("[data-record-filter]").forEach((button) => {
  button.addEventListener("click", () => {
    activeRecordFilter = button.dataset.recordFilter;
    document.querySelectorAll("[data-record-filter]").forEach((item) => {
      const active = item === button;
      item.classList.toggle("bg-orange-50", active);
      item.classList.toggle("font-bold", active);
      item.classList.toggle("text-orange-700", active);
      item.classList.toggle("text-slate-500", !active);
    });
    filterRecords();
  });
});

const recordModal = document.getElementById("recordModal");

function setText(id, value) {
  const element = document.getElementById(id);
  if (element) element.textContent = value;
}

function openRecordModal(row) {
  if (!recordModal) return;
  const initials = (row.dataset.name ?? "").split(/\s+/).map((part) => part[0]).slice(0, 2).join("");
  setText("recordModalTitle", row.dataset.name);
  setText("recordModalInitials", initials);
  setText("recordModalAlias", row.dataset.alias);
  setText("recordModalStatus", row.dataset.status);
  setText("recordModalLocation", row.dataset.location);
  setText("recordModalDate", row.dataset.date);
  setText("recordModalNote", row.dataset.note);
  recordModal.classList.remove("hidden");
  recordModal.classList.add("flex");
  document.body.classList.add("overflow-hidden");
}

function closeRecordModal() {
  if (!recordModal) return;
  recordModal.classList.add("hidden");
  recordModal.classList.remove("flex");
  document.body.classList.remove("overflow-hidden");
}

recordRows.forEach((row) => {
  row.addEventListener("click", () => openRecordModal(row));
  row.addEventListener("keydown", (event) => {
    if (event.key === "Enter" || event.key === " ") {
      event.preventDefault();
      openRecordModal(row);
    }
  });
});
document.getElementById("closeRecordModal")?.addEventListener("click", closeRecordModal);
recordModal?.addEventListener("click", (event) => {
  if (event.target === recordModal) closeRecordModal();
});
document.addEventListener("keydown", (event) => {
  if (event.key === "Escape") {
    closeRecordModal();
    setSidebar(false);
  }
});

const hrdDetailModal = document.getElementById('hrdDetailModal');
if (hrdDetailModal) {
  let detailRequest;
  hrdDetailModal.addEventListener('close', () => detailRequest?.abort());
  document.querySelectorAll('[data-hrd-detail]').forEach(link => {
    link.addEventListener('click', async event => {
      if (event.ctrlKey || event.metaKey || event.shiftKey || event.altKey) return;
      event.preventDefault();
      detailRequest?.abort();
      const request = new AbortController();
      detailRequest = request;
      const body = hrdDetailModal.querySelector('[data-hrd-detail-body]');
      const message = hrdDetailModal.querySelector('[data-hrd-detail-message]');
      const title = hrdDetailModal.querySelector('[data-hrd-detail-title]');
      const subtitle = hrdDetailModal.querySelector('[data-hrd-detail-subtitle]');
      const rows = hrdDetailModal.querySelector('[data-hrd-detail-rows]');
      const editLink = hrdDetailModal.querySelector('[data-hrd-detail-edit]');
      if (editLink) editLink.hidden = true;
      body.hidden = true;
      message.hidden = false;
      message.textContent = 'Memuat rincian penilaian...';
      title.textContent = 'Detail penilaian';
      subtitle.textContent = '';
      rows.replaceChildren();
      hrdDetailModal.showModal();
      document.documentElement.classList.add('overflow-hidden');
      document.body.classList.add('overflow-hidden');
      try {
        const url = new URL(link.href, window.location.href);
        url.searchParams.set('format', 'json');
        const response = await fetch(url, { signal: request.signal, cache: 'no-store', headers: { Accept: 'application/json' } });
        if (!response.ok || !response.headers.get('content-type')?.includes('application/json')) throw new Error('unavailable');
        const assessment = await response.json();
        if (request.signal.aborted) return;
        title.textContent = assessment.Name;
        const status = assessment.Status === 'final' ? 'Sudah diperiksa' : 'Draft';
        subtitle.textContent = `${assessment.Number} · ${assessment.Period} · ${status}`;
        hrdDetailModal.querySelectorAll('[data-hrd-field]').forEach(field => {
          field.textContent = assessment[field.dataset.hrdField] ?? '—';
          if (field.dataset.hrdField === 'Notes' && !assessment.Notes) field.textContent = 'Tidak ada catatan.';
        });
        const details = assessment.Details ?? [];
        details.forEach(detail => {
          const row = document.createElement('tr');
          const values = [detail.Category, detail.Condition, detail.Sanction ? 'Sanksi' : detail.Percentage.Valid ? `${Number(detail.Percentage.Float64).toFixed(0)}%` : '—', detail.Notes || '—'];
          values.forEach((value, index) => {
            const cell = document.createElement('td');
            cell.className = 'px-3 py-3 align-top whitespace-pre-wrap';
            cell.textContent = value;
            if (index === 0 && detail.Description) {
              const description = document.createElement('small');
              description.className = 'mt-1 block text-[10px] leading-5 text-slate-400';
              description.textContent = detail.Description;
              cell.append(description);
            }
            row.append(cell);
          });
          rows.append(row);
        });
        if (!details.length) {
          const row = document.createElement('tr');
          const cell = document.createElement('td');
          cell.colSpan = 4;
          cell.className = 'px-4 py-8 text-center text-slate-500';
          cell.textContent = assessment.Status === 'final' ? 'Sudah diperiksa: tidak ada pelanggaran, potongan 0%.' : 'Belum ada pelanggaran dicatat. Pemeriksaan masih draft.';
          row.append(cell);
          rows.append(row);
        }
        message.hidden = true;
        body.hidden = false;
        if (editLink) {
          editLink.href = `/hrd-assessments/${encodeURIComponent(assessment.ID)}/edit`;
          editLink.hidden = false;
        }
      } catch (error) {
        if (error.name !== 'AbortError') message.textContent = 'Rincian belum dapat dimuat. Tutup dan coba lagi, atau muat ulang halaman jika sesi login berakhir.';
      }
    });
  });
}

function setReportingPicker(dialog, name, id) {
  const hidden = dialog.querySelector(`[data-reporting-id][name="${name}"]`);
  const picker = hidden?.closest("[data-reporting-picker]");
  const search = picker?.querySelector("[data-reporting-search]");
  const option = [...picker?.querySelectorAll("[data-reporting-option]") ?? []].find(item => item.dataset.id === String(id));
  if (!hidden || !search) return;
  hidden.value = option ? option.dataset.id : "";
  search.value = option ? option.dataset.label : "";
  search.setCustomValidity("");
  const list = picker.querySelector("[data-reporting-options]");
  list.hidden = true;
  search.setAttribute("aria-expanded", "false");
}

function syncReportingSupervisors(dialog) {
  const employee = dialog.querySelector('[data-reporting-id][name="employee_assignment_id"]');
  const employeePicker = employee?.closest("[data-reporting-picker]");
  const selected = [...employeePicker?.querySelectorAll("[data-reporting-option]") ?? []].find(option => option.dataset.id === employee?.value);
  const supervisor = dialog.querySelector('[data-reporting-id][name="supervisor_assignment_id"]');
  const supervisorPicker = supervisor?.closest("[data-reporting-picker]");
  const search = supervisorPicker?.querySelector("[data-reporting-search]");
  if (!supervisorPicker || !search) return;
  const rank = Number(selected?.dataset.rank);
  const allowed = option => selected && Number(option.dataset.rank) < rank && option.dataset.employeeId !== selected.dataset.employeeId;
  if (supervisor.value) {
    const chosen = [...supervisorPicker.querySelectorAll("[data-reporting-option]")].find(option => option.dataset.id === supervisor.value);
    if (!chosen || !allowed(chosen)) setReportingPicker(dialog, "supervisor_assignment_id", "");
  }
  search.placeholder = selected ? "Cari NIK, nama, atau store atasan..." : "Pilih karyawan terlebih dahulu";
}

document.querySelectorAll("[data-reporting-picker]").forEach((picker) => {
  const search = picker.querySelector("[data-reporting-search]");
  const hidden = picker.querySelector("[data-reporting-id]");
  const list = picker.querySelector("[data-reporting-options]");
  const options = [...picker.querySelectorAll("[data-reporting-option]")];
  const empty = picker.querySelector("[data-reporting-empty]");
  const close = () => { list.hidden = true; search.setAttribute("aria-expanded", "false"); };
  const isSupervisor = hidden.name === "supervisor_assignment_id";
  const allowed = option => {
    if (!isSupervisor) return true;
    const employee = picker.closest("dialog").querySelector('[data-reporting-id][name="employee_assignment_id"]');
    const employeeOption = [...employee.closest("[data-reporting-picker]").querySelectorAll("[data-reporting-option]")].find(item => item.dataset.id === employee.value);
    return employeeOption && Number(option.dataset.rank) < Number(employeeOption.dataset.rank) && option.dataset.employeeId !== employeeOption.dataset.employeeId;
  };
  const open = (showAll = false) => {
    const query = showAll ? "" : search.value.trim().toLocaleLowerCase("id-ID");
    let matches = 0;
    let eligible = 0;
    options.forEach(option => {
      const canChoose = allowed(option);
      if (canChoose) eligible++;
      option.hidden = !canChoose || !option.dataset.label.toLocaleLowerCase("id-ID").includes(query);
      if (!option.hidden) matches++;
    });
    if (isSupervisor) {
      const employee = picker.closest("dialog").querySelector('[data-reporting-id][name="employee_assignment_id"]');
      empty.textContent = !employee.value
        ? "Pilih penempatan karyawan terlebih dahulu."
        : eligible === 0
          ? "Belum ada karyawan aktif dengan tingkatan jabatan lebih tinggi dalam store yang dapat Anda akses."
          : "Atasan tidak ditemukan untuk pencarian ini.";
    }
    empty.hidden = matches !== 0;
    list.hidden = false;
    search.setAttribute("aria-expanded", "true");
  };
  search.addEventListener("focus", () => { if (!hidden.value) open(); });
  search.addEventListener("click", () => { if (hidden.value) open(true); });
  search.addEventListener("input", () => { hidden.value = ""; search.setCustomValidity(""); if (!isSupervisor) syncReportingSupervisors(picker.closest("dialog")); open(); });
  options.forEach(option => option.addEventListener("click", () => {
    search.value = option.dataset.label;
    hidden.value = option.dataset.id;
    search.setCustomValidity("");
    if (!isSupervisor) syncReportingSupervisors(picker.closest("dialog"));
    close();
    search.focus({ preventScroll: true });
  }));
  search.addEventListener("keydown", event => {
    if (event.key === "Escape") close();
    if (event.key === "ArrowDown" && list.hidden && hidden.value) open(true);
    if (event.key === "ArrowDown" && !list.hidden) {
      const first = options.find(option => !option.hidden);
      if (first) { event.preventDefault(); first.focus(); }
    }
  });
  list.addEventListener("keydown", event => {
    if (event.key === "Escape") { close(); search.focus(); }
    if (event.key === "ArrowDown" || event.key === "ArrowUp") {
      const visible = options.filter(option => !option.hidden);
      const next = visible[visible.indexOf(document.activeElement) + (event.key === "ArrowDown" ? 1 : -1)];
      if (next) { event.preventDefault(); next.focus(); }
    }
  });
  document.addEventListener("pointerdown", event => { if (!picker.contains(event.target)) close(); });
});

document.querySelectorAll("#createReportingDialog form, #editReportingDialog form").forEach(form => {
  form.addEventListener("submit", event => {
    for (const picker of form.querySelectorAll("[data-reporting-picker]")) {
      if (picker.querySelector("[data-reporting-id]").value) continue;
      event.preventDefault();
      const search = picker.querySelector("[data-reporting-search]");
      search.setCustomValidity("Pilih data dari hasil pencarian.");
      search.reportValidity();
      return;
    }
  });
});

document.querySelectorAll("[data-open-dialog]").forEach((button) => {
  button.addEventListener("click", () => {
    const dialog = document.getElementById(button.dataset.openDialog);
    if (!dialog) return;
    if (dialog.id === "createReportingDialog") {
      setReportingPicker(dialog, "employee_assignment_id", button.dataset.reportingAssignmentId ?? "");
      setReportingPicker(dialog, "supervisor_assignment_id", "");
      syncReportingSupervisors(dialog);
    }
    if (button.dataset.startDate) {
      const date = dialog.querySelector("[data-assessment-start-date]");
      if (date) {
        const parsed = new Date(`${button.dataset.startDate}T00:00:00`);
        date.textContent = Number.isNaN(parsed.getTime()) ? button.dataset.startDate : new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "long", year: "numeric" }).format(parsed);
      }
    }
    dialog.showModal();
    const content = dialog.firstElementChild;
    if (content) content.scrollTop = 0;
    document.documentElement.classList.add("overflow-hidden");
    document.body.classList.add("overflow-hidden");
  });
});
const swapMembersDialog = document.getElementById("swapMembersDialog");
document.querySelectorAll("[data-swap-details]").forEach((button) => {
  button.addEventListener("click", async () => {
    if (!swapMembersDialog) return;
    const summary = swapMembersDialog.querySelector("[data-swap-summary]");
    const message = swapMembersDialog.querySelector("[data-swap-message]");
    const table = swapMembersDialog.querySelector("[data-swap-table]");
    const body = swapMembersDialog.querySelector("[data-swap-members]");
    summary.textContent = "Memuat detail pertukaran...";
    message.textContent = "Memuat bawahan...";
    message.classList.remove("hidden");
    table.classList.add("hidden");
    body.replaceChildren();
    swapMembersDialog.showModal();
    document.documentElement.classList.add("overflow-hidden");
    document.body.classList.add("overflow-hidden");
    try {
      const response = await fetch(button.dataset.swapDetails, { headers: { Accept: "application/json" } });
      if (!response.ok) throw new Error("Gagal memuat detail");
      const data = await response.json();
      if (!swapMembersDialog.open) return;
      summary.textContent = `${data.date} · ${data.supervisorA} ↔ ${data.supervisorB} · ${data.expected} bawahan tercatat`;
      for (const [index, member] of data.members.entries()) {
        const row = document.createElement("tr");
        const values = [String(index + 1), `${member.name} (${member.number})`, `${member.department} / ${member.position}`, member.store, member.from, member.to];
        for (const value of values) {
          const cell = document.createElement("td");
          cell.className = "px-3 py-3 align-top text-slate-700";
          cell.textContent = value;
          row.append(cell);
        }
        body.append(row);
      }
      if (data.members.length) table.classList.remove("hidden");
      if (data.members.length < data.expected) {
        message.textContent = `${data.expected - data.members.length} bawahan dari riwayat ini tidak dapat ditampilkan karena data penempatan atau karyawannya sudah berubah atau dihapus.`;
      } else if (!data.members.length) {
        message.textContent = "Tidak ada bawahan yang berpindah pada pertukaran ini.";
      } else {
        message.classList.add("hidden");
      }
    } catch (_) {
      if (swapMembersDialog.open) message.textContent = "Detail bawahan belum dapat dimuat. Coba lagi atau muat ulang halaman.";
    }
  });
});
document.querySelectorAll("[data-close-dialog]").forEach((button) => {
  button.addEventListener("click", () => button.closest("dialog")?.close());
});
document.querySelectorAll("dialog").forEach((dialog) => {
  dialog.addEventListener("click", (event) => {
    if (event.target === dialog) dialog.close();
  });
  dialog.addEventListener("close", () => {
    if (!document.querySelector("dialog[open]")) {
      document.documentElement.classList.remove("overflow-hidden");
      document.body.classList.remove("overflow-hidden");
    }
  });
});

document.querySelectorAll("[data-edit-role]").forEach((button) => {
  button.addEventListener("click", () => {
    const dialog = document.getElementById("editRoleDialog");
    const form = document.getElementById("editRoleForm");
    if (!dialog || !form) return;
    form.action = `/settings/roles/${button.dataset.id}/update`;
    form.elements.name.value = button.dataset.name;
    form.elements.guard_name.value = button.dataset.guard;
    form.elements.description.value = button.dataset.description;
    dialog.showModal();
  });
});

document.querySelectorAll("[data-edit-permission]").forEach((button) => {
  button.addEventListener("click", () => {
    const dialog = document.getElementById("editPermissionDialog");
    const form = document.getElementById("editPermissionForm");
    if (!dialog || !form) return;
    form.action = `/settings/permissions/${button.dataset.id}/update`;
    form.elements.name.value = button.dataset.name;
    form.elements.guard_name.value = button.dataset.guard;
    form.elements.description.value = button.dataset.description;
    dialog.showModal();
  });
});

document.querySelectorAll("[data-edit-user]").forEach((button) => {
  button.addEventListener("click", () => {
    const dialog = document.getElementById("editUserDialog");
    const form = document.getElementById("editUserForm");
    if (!dialog || !form) return;
    form.action = `/settings/users/${button.dataset.id}/update`;
    form.elements.name.value = button.dataset.name ?? "";
    form.elements.employee_number.value = button.dataset.employeeNumber ?? "";
    form.elements.username.value = button.dataset.username ?? "";
    form.elements.email.value = button.dataset.email ?? "";
    form.elements.phone.value = button.dataset.phone ?? "";
    form.elements.password.value = "";
    form.elements.status.value = button.dataset.status ?? "active";
    form.elements.store_id.value = button.dataset.storeId ?? "";
    form.elements.role_id.value = button.dataset.roleId ?? "";
    form.elements.employee_number.dispatchEvent(new Event("input", { bubbles: true }));
    dialog.showModal();
  });
});

const employeeDirectory = new Map([...document.querySelectorAll("[data-employee-directory] [data-employee-number]")].map((item) => [item.dataset.employeeNumber.trim().toUpperCase(), item.dataset.employeeName]));
document.querySelectorAll('form input[name="employee_number"]').forEach((input) => {
  const output = input.form?.querySelector("[data-employee-lookup-name]");
  const updateEmployeeName = () => {
    if (output) output.value = employeeDirectory.get(input.value.trim().toUpperCase()) ?? "";
  };
  input.addEventListener("input", updateEmployeeName);
  input.addEventListener("change", updateEmployeeName);
  updateEmployeeName();
});

document.querySelectorAll("[data-edit-store]").forEach((button) => {
  button.addEventListener("click", () => {
    const dialog = document.getElementById("editStoreDialog");
    const form = document.getElementById("editStoreForm");
    if (!dialog || !form) return;
    form.action = `/master/stores/${button.dataset.id}/update`;
    if (form.elements.question_group_id) form.elements.question_group_id.value = button.dataset.questionGroupId ?? "";
 if (form.elements.employment_status) form.elements.employment_status.value = button.dataset.employmentStatus ?? "trainee";
    form.elements.code.value = button.dataset.code ?? "";
    form.elements.name.value = button.dataset.name ?? "";
    form.elements.address.value = button.dataset.address ?? "";
    form.elements.phone.value = button.dataset.phone ?? "";
    form.elements.timezone.value = button.dataset.timezone ?? "Asia/Jakarta";
    form.elements.status.value = button.dataset.status ?? "active";
    dialog.showModal();
  });
});

document.querySelectorAll("[data-edit-aspect]").forEach((button) => {
  button.addEventListener("click", () => {
    const dialog = document.getElementById("editAspectDialog");
    const form = document.getElementById("editAspectForm");
    if (!dialog || !form) return;
    form.action = `/master/assessment-aspects/${button.dataset.id}/update`;
    if (form.elements.employment_status) form.elements.employment_status.value = button.dataset.employmentStatus ?? "trainee";
    form.elements.code.value = button.dataset.code ?? "";
    form.elements.name.value = button.dataset.name ?? "";
    form.elements.sort_order.value = button.dataset.sortOrder ?? "";
    dialog.showModal();
  });
});

document.querySelectorAll("[data-edit-criterion]").forEach((button) => {
  button.addEventListener("click", () => {
    const dialog = document.getElementById("editCriterionDialog");
    const form = document.getElementById("editCriterionForm");
    if (!dialog || !form) return;
    form.action = `/master/assessment-criteria/${button.dataset.id}/update`;
    const positionIDs = (document.querySelector(`[data-criterion-position-directory] [data-criterion-id="${button.dataset.id}"]`)?.dataset.positionIds ?? "").split(",");
    [...form.elements.position_ids.options].forEach((option) => { option.selected = positionIDs.includes(option.value); });
    form.elements.aspect_id.value = button.dataset.aspectId ?? "";
    if (form.elements.employment_status) form.elements.employment_status.value = button.dataset.employmentStatus ?? "trainee";
    form.elements.code.value = button.dataset.code ?? "";
    form.elements.description.value = button.dataset.description ?? "";
    form.elements.weight.value = button.dataset.weight ?? "1";
    form.elements.sort_order.value = button.dataset.sortOrder ?? "";
    dialog.showModal();
  });
});

function filterRuleCriteria(form, aspectId, selectedCriterion = "") {
  const criterion = form?.querySelector("[data-rule-criterion]");
	const rubric = form?.querySelector("[data-rule-rubric]");
	const departmentId = rubric?.selectedOptions[0]?.dataset.departmentId ?? "";
  if (!criterion) return;
	const available = Boolean(aspectId && departmentId);
  criterion.disabled = !available;
  const placeholder = criterion.options[0];
  if (placeholder) placeholder.textContent = available ? "Pilih subaspek" : "Pilih aspek terlebih dahulu";
  [...criterion.options].slice(1).forEach((option) => {
		const visible = option.dataset.aspectId === String(aspectId) && option.dataset.departmentId === departmentId;
    option.hidden = !visible;
    option.disabled = !visible;
  });
  criterion.value = selectedCriterion;
  if (!criterion.value) criterion.value = "";
}

document.querySelectorAll("[data-rule-form]").forEach((form) => {
  const aspect = form.querySelector("[data-rule-aspect]");
	const rubric = form.querySelector("[data-rule-rubric]");
  aspect?.addEventListener("change", () => filterRuleCriteria(form, aspect.value));
	rubric?.addEventListener("change", () => filterRuleCriteria(form, aspect?.value ?? ""));
  filterRuleCriteria(form, aspect?.value ?? "");
});

document.querySelectorAll("[data-edit-rule]").forEach((button) => {
  button.addEventListener("click", () => {
    const dialog = document.getElementById("editRuleDialog");
    const form = document.getElementById("editRuleForm");
    if (!dialog || !form) return;
		form.action = `/master/assessment-score-rules/${button.dataset.rubricId}/${button.dataset.criterionId}/${button.dataset.score}/update`;
		form.elements.rubric_id.value = button.dataset.rubricId ?? "";
    const criterionID = button.dataset.criterionId ?? "";
    const criterionOption = [...form.elements.criterion_id.options].find((option) => option.value === criterionID);
    const aspect = form.querySelector("[data-rule-aspect]");
    if (aspect) aspect.value = criterionOption?.dataset.aspectId ?? "";
    filterRuleCriteria(form, aspect?.value ?? "", criterionID);
    form.elements.score.value = button.dataset.score ?? "";
    form.elements.finding_min.value = button.dataset.findingMin ?? "";
    form.elements.finding_max.value = button.dataset.findingMax ?? "";
    form.elements.description.value = button.dataset.description ?? "";
    form.elements.special_deduction_percentage.value = button.dataset.specialDeduction ?? "";
    dialog.showModal();
  });
});

document.querySelectorAll("[data-edit-organization]").forEach((button) => {
  button.addEventListener("click", () => {
    const names = {
      "job-level": ["editJobLevelDialog", "editJobLevelForm", "job-levels"],
      position: ["editPositionDialog", "editPositionForm", "positions"],
      company: ["editCompanyDialog", "editCompanyForm", "companies"],
      department: ["editDepartmentDialog", "editDepartmentForm", "departments"],
    };
    const config = names[button.dataset.kind];
    if (!config) return;
    const dialog = document.getElementById(config[0]);
    const form = document.getElementById(config[1]);
    if (!dialog || !form) return;
    form.action = `/master/${config[2]}/${button.dataset.id}/update`;
    if (form.elements.employment_status) form.elements.employment_status.value = button.dataset.employmentStatus ?? "trainee";
    form.elements.code.value = button.dataset.code ?? "";
    form.elements.name.value = button.dataset.name ?? "";
    if (form.elements.rank_order) form.elements.rank_order.value = button.dataset.rankOrder ?? "";
    if (form.elements.job_level_id) form.elements.job_level_id.value = button.dataset.jobLevelId ?? "";
    if (form.elements.department_id && button.dataset.kind === "position") {
      const mapping = document.querySelector(`[data-position-departments] [data-position-id="${button.dataset.id}"]`);
      form.elements.department_id.value = mapping?.dataset.departmentId ?? "";
    }
    dialog.showModal();
  });
});

document.querySelectorAll("[data-edit-employee]").forEach((button) => {
  button.addEventListener("click", () => {
    const dialog = document.getElementById("editEmployeeDialog");
    const form = document.getElementById("editEmployeeForm");
    if (!dialog || !form) return;
    form.action = `/master/employees/${button.dataset.id}/update`;
    form.elements.employee_number.value = button.dataset.number ?? "";
    form.elements.name.value = button.dataset.name ?? "";
    form.elements.email.value = button.dataset.email ?? "";
    form.elements.phone.value = button.dataset.phone ?? "";
    form.elements.status.value = button.dataset.status ?? "active";
    const details = document.querySelector(`[data-employee-details] [data-employee-id="${button.dataset.id}"]`);
    const values = { company_id: "companyId", birth_place: "birthPlace", birth_date: "birthDate", gender: "gender", address: "address", joined_date: "joinedDate", employment_ended_at: "employmentEndedAt", employment_status: "employmentStatus", emergency_contact_name: "emergencyName", emergency_contact_phone: "emergencyPhone", emergency_contact_relationship: "emergencyRelationship" };
    Object.entries(values).forEach(([field, data]) => { form.elements[field].value = (field === "company_id" && details?.dataset[data] === "0") ? "" : (details?.dataset[data] ?? ""); });
    form.elements.department_id.value = details?.dataset.departmentId ?? "";
    form.elements.department_id.dispatchEvent(new Event("change", { bubbles: true }));
    form.elements.position_id.value = details?.dataset.positionId ?? "";
    form.elements.store_id.value = details?.dataset.storeId ?? "";
    form.elements.assignment_started_at.value = details?.dataset.assignmentStartedAt ?? "";
    dialog.showModal();
  });
});

document.querySelectorAll("[data-edit-profile]").forEach((button) => {
  button.addEventListener("click", () => {
    const dialog = document.getElementById("editProfileDialog");
    const form = document.getElementById("editProfileForm");
    if (!dialog || !form) return;
    form.action = `/master/employee-profiles/${button.dataset.id}/update`;
    const values = { company_id: "companyId", birth_place: "birthPlace", birth_date: "birthDate", gender: "gender", address: "address", joined_date: "joinedDate", employment_ended_at: "employmentEndedAt", employment_status: "employmentStatus", photo_path: "photoPath", emergency_contact_name: "emergencyName", emergency_contact_phone: "emergencyPhone", emergency_contact_relationship: "emergencyRelationship" };
    Object.entries(values).forEach(([field, data]) => { form.elements[field].value = (field === "company_id" && button.dataset[data] === "0") ? "" : (button.dataset[data] ?? ""); });
    dialog.showModal();
  });
});

document.querySelectorAll("[data-edit-assignment]").forEach((button) => {
  button.addEventListener("click", () => {
    const dialog = document.getElementById("editAssignmentDialog");
    const form = document.getElementById("editAssignmentForm");
    if (!dialog || !form) return;
    form.action = `/master/employee-assignments/${button.dataset.id}/update`;
    const values = { employee_id: "employeeId", position_id: "positionId", department_id: "departmentId", store_id: "storeId", started_at: "startedAt" };
    Object.entries(values).forEach(([field, data]) => { form.elements[field].value = (field === "company_id" && button.dataset[data] === "0") ? "" : (button.dataset[data] ?? ""); });
    dialog.showModal();
  });
});

document.querySelectorAll("[data-assignment-fields]").forEach((fields) => {
  const position = fields.querySelector('[name="position_id"]');
  const department = fields.querySelector('[name="department_id"]');
  if (!position || !department) return;
  const syncDepartment = () => {
    department.value = position.selectedOptions[0]?.dataset.departmentId ?? "";
  };
  const filterPositions = () => {
    const departmentID = department.value;
    [...position.options].slice(1).forEach((option) => {
      const visible = !departmentID || option.dataset.departmentId === departmentID;
      option.hidden = !visible;
      option.disabled = !visible;
    });
    if (position.value && position.selectedOptions[0]?.dataset.departmentId !== departmentID) position.value = "";
  };
  position.addEventListener("change", syncDepartment);
  department.addEventListener("change", filterPositions);
  filterPositions();
});

document.querySelectorAll("[data-edit-reporting]").forEach((button) => {
  button.addEventListener("click", () => {
    const dialog = document.getElementById("editReportingDialog");
    const form = document.getElementById("editReportingForm");
    if (!dialog || !form) return;
    form.action = `/master/employee-reporting-lines/${button.dataset.id}/update`;
    setReportingPicker(dialog, "employee_assignment_id", button.dataset.employeeAssignmentId ?? "");
    setReportingPicker(dialog, "supervisor_assignment_id", button.dataset.supervisorAssignmentId ?? "");
    syncReportingSupervisors(dialog);
    form.elements.started_at.value = button.dataset.startedAt ?? "";
    form.elements.ended_at.value = button.dataset.endedAt ?? "";
    dialog.showModal();
  });
});

const assessmentForm = document.getElementById("assessmentForm");
if (assessmentForm) {
  const trainee = document.getElementById("assessmentTrainee");
  const assessmentDate = assessmentForm.elements.assessment_date;
  if (assessmentDate && !assessmentDate.value) assessmentDate.value = new Date().toISOString().slice(0, 10);

  const enhanceTraineeSelect = () => {
    if (!trainee || trainee.dataset.enhanced === "true") return;
    trainee.dataset.enhanced = "true";
    trainee.required = false;

    const options = [...trainee.options].filter((option) => option.value);
    const wrapper = document.createElement("div");
    wrapper.className = "relative mt-2";
    wrapper.innerHTML = `
      <div class="relative">
        <i class="fa-solid fa-magnifying-glass pointer-events-none absolute left-4 top-1/2 -translate-y-1/2 text-sm text-slate-400"></i>
        <input type="text" data-trainee-search autocomplete="off" role="combobox" aria-autocomplete="list" aria-expanded="false" aria-controls="traineeAutocompleteList" required placeholder="Cari NIK atau nama trainee..." class="w-full rounded-xl border border-slate-200 bg-white py-3 pl-10 pr-10 text-sm font-normal outline-none transition focus:border-orange-400 focus:ring-4 focus:ring-orange-100">
        <button type="button" data-trainee-clear class="absolute right-2 top-1/2 hidden size-8 -translate-y-1/2 place-items-center rounded-lg text-slate-400 hover:bg-slate-100 hover:text-slate-600" aria-label="Hapus pilihan"><i class="fa-solid fa-xmark"></i></button>
      </div>
      <div id="traineeAutocompleteList" data-trainee-options role="listbox" class="absolute z-40 mt-2 hidden max-h-72 w-full overflow-y-auto rounded-xl border border-slate-200 bg-white p-1.5 shadow-xl shadow-slate-900/10"></div>`;
    trainee.before(wrapper);
    trainee.classList.add("hidden");

    const search = wrapper.querySelector("[data-trainee-search]");
    const list = wrapper.querySelector("[data-trainee-options]");
    const clear = wrapper.querySelector("[data-trainee-clear]");
    let activeIndex = -1;
    let visibleOptions = [];

    const closeList = () => {
      list.classList.add("hidden");
      search.setAttribute("aria-expanded", "false");
      activeIndex = -1;
    };

    const choose = (option) => {
      trainee.value = option.value;
      search.value = option.textContent.trim();
      search.setCustomValidity("");
      clear.classList.remove("hidden");
      clear.classList.add("grid");
      trainee.dispatchEvent(new Event("change", { bubbles: true }));
      closeList();
    };

    const render = () => {
      const query = search.value.trim().toLowerCase();
      visibleOptions = options.filter((option) => option.textContent.toLowerCase().includes(query));
      list.replaceChildren();
      visibleOptions.slice(0, 50).forEach((option, index) => {
        const button = document.createElement("button");
        button.type = "button";
        button.setAttribute("role", "option");
        button.className = "flex w-full items-center gap-3 rounded-lg px-3 py-2.5 text-left text-xs text-slate-700 hover:bg-orange-50 hover:text-orange-700";
        button.innerHTML = '<span class="grid size-8 shrink-0 place-items-center rounded-lg bg-orange-100 font-bold text-orange-700"><i class="fa-solid fa-user-graduate"></i></span><span class="min-w-0"><strong class="block truncate"></strong><small class="mt-0.5 block truncate text-[10px] text-slate-400"></small></span>';
        button.querySelector("strong").textContent = option.textContent.trim();
        button.querySelector("small").textContent = `${option.dataset.position || "—"} · ${option.dataset.department || "—"} · ${option.dataset.store || "—"}`;
        button.addEventListener("mousedown", (event) => event.preventDefault());
        button.addEventListener("click", () => choose(option));
        list.append(button);
        if (index === activeIndex) {
          button.classList.add("bg-orange-50", "text-orange-700");
          button.scrollIntoView({ block: "nearest" });
        }
      });
      if (!visibleOptions.length) {
        const empty = document.createElement("p");
        empty.className = "px-3 py-5 text-center text-xs text-slate-400";
        empty.textContent = "Trainee tidak ditemukan.";
        list.append(empty);
      }
      list.classList.remove("hidden");
      search.setAttribute("aria-expanded", "true");
    };

    search.addEventListener("focus", render);
    search.addEventListener("input", () => {
      if (trainee.value) {
        trainee.value = "";
        trainee.dispatchEvent(new Event("change", { bubbles: true }));
      }
      clear.classList.add("hidden");
      clear.classList.remove("grid");
      search.setCustomValidity("Pilih trainee dari hasil pencarian.");
      activeIndex = -1;
      render();
    });
    search.addEventListener("keydown", (event) => {
      if (event.key === "ArrowDown" || event.key === "ArrowUp") {
        event.preventDefault();
        if (list.classList.contains("hidden")) render();
        const last = Math.min(visibleOptions.length, 50) - 1;
        activeIndex = event.key === "ArrowDown" ? Math.min(activeIndex + 1, last) : Math.max(activeIndex - 1, 0);
        render();
      } else if (event.key === "Enter" && activeIndex >= 0 && visibleOptions[activeIndex]) {
        event.preventDefault();
        choose(visibleOptions[activeIndex]);
      } else if (event.key === "Escape") closeList();
    });
    clear.addEventListener("click", () => {
      trainee.value = "";
      search.value = "";
      search.setCustomValidity("Pilih trainee dari hasil pencarian.");
      clear.classList.add("hidden");
      clear.classList.remove("grid");
      trainee.dispatchEvent(new Event("change", { bubbles: true }));
      search.focus();
      render();
    });
    document.addEventListener("click", (event) => {
      if (!wrapper.contains(event.target)) closeList();
    });

    const selected = trainee.selectedOptions[0];
    if (selected?.value) choose(selected);
  };

  enhanceTraineeSelect();

  const updateTraineeSummary = () => {
    const option = trainee?.selectedOptions[0];
    const values = { number: "number", position: "position", department: "department", store: "store" };
    Object.entries(values).forEach(([target, data]) => {
      const element = assessmentForm.querySelector(`[data-trainee-${target}]`);
      if (element) element.textContent = option?.dataset[data] || "—";
    });
  };
  trainee?.addEventListener("change", updateTraineeSummary);
  updateTraineeSummary();

  const updateAssessmentTotal = () => {
    const groups = [...new Set([...assessmentForm.querySelectorAll('input[type="radio"][name^="score_"]:enabled')].map((input) => input.name))];
    let total = 0;
    let totalWeight = 0;
    let filled = 0;
    let specialDeduction = 0;
    groups.forEach((name) => {
      const selected = assessmentForm.querySelector(`input[type="radio"][name="${name}"]:checked`);
      if (!selected) return;
      const criterionWeight = Number(selected.closest('[data-rubric-row]').dataset.weight);
      total += Number(selected.value) * criterionWeight;
      specialDeduction = Math.max(specialDeduction, Number(selected.dataset.specialDeduction) || 0);
      totalWeight += criterionWeight;
      filled += 1;
			const criterionKey = name.replace("score_", "");
			const description = assessmentForm.querySelector(`[data-score-description="${criterionKey}"]`);
      if (description) description.textContent = selected.dataset.ruleDescription || "";
    });
    const average = filled === groups.length && totalWeight ? Math.round(total / totalWeight * 100) / 100 : 0;
    const category = [...assessmentForm.querySelectorAll("[data-result-category]")].find((item) => average >= Number(item.dataset.minimum) && average <= Number(item.dataset.maximum));
    const effectiveAverage = Math.round(average * (100 - specialDeduction)) / 100;
    const rating = average <= 0 ? "Belum lengkap" : specialDeduction > 0 ? `Potongan khusus ${specialDeduction}%` : category?.dataset.name ?? "Kategori belum diatur";
    const weight = assessmentForm.querySelector("[data-assessment-weight]");
    const averageElement = assessmentForm.querySelector("[data-assessment-average]");
    const ratingElement = assessmentForm.querySelector("[data-assessment-rating]");
    if (weight) weight.textContent = `${filled}/${groups.length}`;
    if (averageElement) averageElement.textContent = effectiveAverage.toFixed(2);
    if (ratingElement) ratingElement.textContent = rating;
    const specialSummary = assessmentForm.querySelector("[data-special-summary]");
    if (specialSummary) {
      specialSummary.hidden = specialDeduction <= 0;
      specialSummary.textContent = specialDeduction > 0 ? `Rata-rata sebelum potongan ${average.toFixed(2)}. Potongan khusus tertinggi ${specialDeduction}%; hasil akhir ${effectiveAverage.toFixed(2)}.` : "";
    }
  };
  assessmentForm.querySelectorAll('input[type="radio"][name^="score_"]').forEach((input) => input.addEventListener("change", updateAssessmentTotal));
  const updateRubric = () => {
    const department = trainee?.selectedOptions[0]?.dataset.departmentId;
    const month = Number(assessmentForm.elements.training_month.value);
    const rows = [...assessmentForm.querySelectorAll('[data-rubric-row]')];
    const available = rows.filter(row => row.dataset.employmentStatus === trainee?.selectedOptions[0]?.dataset.employmentStatus && row.dataset.departmentId === department && month >= Number(row.dataset.monthFrom));
    const exact = available.filter(row => !Number(row.dataset.monthTo) || month <= Number(row.dataset.monthTo));
    const latestStart = available.length ? Math.max(...available.map(row => Number(row.dataset.monthFrom))) : 0;
    const fallback = !exact.length && latestStart > 0;
    const matches = exact.length ? exact : available.filter(row => Number(row.dataset.monthFrom) === latestStart);
    const rubrics = new Set(matches.map(row => row.dataset.rubricId));
    const complete = matches.length > 0 && matches.every(row => row.dataset.rubricComplete === "true");
    const valid = rubrics.size === 1 && complete && month >= 1 && month <= 24;
    rows.forEach(row => {
      const visible = valid && matches.includes(row);
      row.hidden = !visible;
      row.querySelectorAll('input').forEach(input => {
        input.disabled = !visible;
        if (!visible && input.type === 'radio') input.checked = false;
      });
      if (visible) {
        row.cells[0].textContent = String(matches.indexOf(row) + 1);
        if (!assessmentForm.action.endsWith('/update') && !row.querySelector('input[type="radio"]:checked')) {
          const highest = row.querySelector('input[type="radio"][value="5"]');
          if (highest) highest.checked = true;
        }
      }
    });
    const message = assessmentForm.querySelector('[data-rubric-message]');
		if (message) message.textContent = !trainee?.value ? 'Pilih trainee dan bulan pelatihan untuk menampilkan rubrik.' : valid ? `Rubrik aktif: ${matches[0].dataset.rubricName}${fallback ? ' (menggunakan periode terakhir)' : ''}` : 'Rubrik jabatan ini belum tersedia atau belum lengkap. Hubungi pengelola master penilaian.';
    assessmentForm.querySelector('[data-submit-final]').disabled = !valid;
    updateAssessmentTotal();
  };
  trainee?.addEventListener('change', updateRubric);
  assessmentForm.elements.training_month.addEventListener('input', updateRubric);

  const placementStart = document.createElement("span");
  placementStart.innerHTML = 'Mulai jabatan: <strong data-trainee-started-at>—</strong>';
  const traineeSummary = assessmentForm.querySelector("[data-trainee-store]")?.closest("div");
  traineeSummary?.classList.replace("lg:grid-cols-4", "lg:grid-cols-5");
  traineeSummary?.append(placementStart);
  const traineeStarts = new Map([...assessmentForm.querySelectorAll("[data-trainee-start-record]")].map((item) => [item.dataset.employeeId, item.dataset.startedAt]));
  const updateTrainingMonth = (recalculate = true) => {
    const startedAt = traineeStarts.get(trainee?.value ?? "") ?? "";
    const startElement = assessmentForm.querySelector("[data-trainee-started-at]");
    if (startElement) startElement.textContent = startedAt ? new Intl.DateTimeFormat("id-ID", { day: "2-digit", month: "long", year: "numeric" }).format(new Date(`${startedAt}T00:00:00`)) : "—";
    if (!recalculate || !startedAt || !assessmentDate?.value) return;
    const start = new Date(`${startedAt}T00:00:00`);
    const assessed = new Date(`${assessmentDate.value}T00:00:00`);
    const calculated = (assessed.getFullYear() - start.getFullYear()) * 12 + assessed.getMonth() - start.getMonth() + (start.getDate() <= 15 ? 1 : 0);
    assessmentForm.elements.training_month.value = calculated < 1 ? "" : String(Math.min(24, calculated));
    assessmentForm.elements.training_month.dispatchEvent(new Event("input", { bubbles: true }));
  };
  if (assessmentDate && !assessmentDate.value) {
    const now = new Date();
    assessmentDate.value = `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, "0")}-${String(now.getDate()).padStart(2, "0")}`;
  }
  trainee?.addEventListener("change", updateTrainingMonth);
  assessmentDate?.addEventListener("change", updateTrainingMonth);
  updateTrainingMonth(!assessmentForm.action.endsWith("/update"));
  updateRubric();

  assessmentForm.querySelector("[data-submit-final]")?.addEventListener("click", (event) => {
    const total = assessmentForm.querySelectorAll('input[type="radio"][name^="score_"]:enabled:checked').length;
    const expected = new Set([...assessmentForm.querySelectorAll('input[type="radio"][name^="score_"]:enabled')].map((input) => input.name)).size;
    const hasFindings = [...assessmentForm.querySelectorAll('input[type="radio"][name^="score_"]:enabled:checked')].some(input => Number(input.value) < 5);
    if (!expected || total !== expected || (hasFindings && !assessmentForm.elements.notes.value.trim())) {
      event.preventDefault();
      showDashboardToast("Lengkapi semua nilai dan isi catatan jika ada temuan sebelum menyimpan.");
    }
  });
}

document.querySelectorAll("[data-user-store-row]").forEach((row) => {
  const checkbox = row.querySelector("[data-user-store-checkbox]");
  const role = row.querySelector("[data-user-store-role]");
  const defaultRadio = row.querySelector("[data-user-store-default]");
  checkbox?.addEventListener("change", () => {
    const enabled = checkbox.checked;
    if (role) role.disabled = !enabled;
    if (defaultRadio) {
      defaultRadio.disabled = !enabled;
      if (!enabled) defaultRadio.checked = false;
    }
    if (enabled && !document.querySelector("[data-user-store-default]:checked")) defaultRadio.checked = true;
  });
});

const employeeDeleteDialog = document.getElementById("employeeDeleteDialog");
let employeeDeleteForm = null;
let employeeDeleteRequest = 0;
employeeDeleteDialog?.addEventListener("close", () => {
  employeeDeleteForm = null;
  employeeDeleteRequest++;
});
employeeDeleteDialog?.querySelector("[data-delete-confirm]").addEventListener("click", (event) => {
  if (!employeeDeleteForm || event.currentTarget.disabled) return;
  event.currentTarget.disabled = true;
  event.currentTarget.querySelector("[data-delete-confirm-label]").textContent = "Menghapus?";
  event.currentTarget.querySelector("[data-delete-confirm-icon]").className = "fa-solid fa-spinner fa-spin mr-2";
  employeeDeleteForm.submit();
});
async function openEmployeeDeleteDialog(form) {
  if (!employeeDeleteDialog) return;
  const request = ++employeeDeleteRequest;
  employeeDeleteForm = form;
  const name = employeeDeleteDialog.querySelector("[data-delete-employee-name]");
  const status = employeeDeleteDialog.querySelector("[data-delete-status]");
  const relations = employeeDeleteDialog.querySelector("[data-delete-relations]");
  const items = employeeDeleteDialog.querySelector("[data-delete-items]");
  const confirm = employeeDeleteDialog.querySelector("[data-delete-confirm]");
  name.textContent = form.closest("tr")?.querySelector("strong")?.textContent ?? "Karyawan";
  status.textContent = "Memuat data terkait?";
  relations.hidden = true;
  items.replaceChildren();
  confirm.disabled = true;
  confirm.querySelector("[data-delete-confirm-label]").textContent = "Hapus permanen";
  confirm.querySelector("[data-delete-confirm-icon]").className = "fa-solid fa-trash-can mr-2";
  employeeDeleteDialog.showModal();
  employeeDeleteDialog.querySelector("[data-delete-cancel]").focus();
  if (!form.dataset.employeeDeletePreview) {
    status.textContent = form.dataset.confirm;
    confirm.disabled = false;
    return;
  }
  try {
    const response = await fetch(form.dataset.employeeDeletePreview, { headers: { Accept: "application/json" } });
    if (!response.ok) throw new Error("Preview gagal");
    const preview = await response.json();
    if (request !== employeeDeleteRequest || !employeeDeleteDialog.open) return;
    name.textContent = preview.name;
    preview.items.forEach(item => {
      const row = document.createElement("li");
      row.className = "flex items-start justify-between gap-4 px-4 py-3 text-sm";
      const label = document.createElement("span");
      label.className = "min-w-0 leading-6 text-slate-600";
      label.textContent = item.label;
      const count = document.createElement("span");
      count.className = "shrink-0 rounded-lg bg-slate-100 px-2.5 py-1 text-xs font-bold tabular-nums text-slate-700";
      count.textContent = String(item.count);
      row.append(label, count);
      items.append(row);
    });
    relations.hidden = false;
    status.textContent = "Berikut jumlah data yang terhubung dengan karyawan ini.";
    confirm.disabled = false;
  } catch {
    if (request !== employeeDeleteRequest || !employeeDeleteDialog.open) return;
    status.textContent = "Data terkait gagal dimuat. Tutup modal lalu coba kembali. Karyawan belum dihapus.";
  }
}

document.querySelectorAll("form[data-confirm]").forEach((form) => {
  const deleteButton = form.querySelector("button");
  if (deleteButton && !deleteButton.title) deleteButton.title = deleteButton.disabled ? "Data dilindungi" : "Hapus";
  form.addEventListener("submit", async (event) => {
    event.preventDefault();

    if (form.hasAttribute("data-employee-delete")) {
      openEmployeeDeleteDialog(form);
      return;
    }
    const confirmationText = form.dataset.confirm;
    if (typeof Swal === "undefined") {
      if (window.confirm(confirmationText)) form.submit();
      return;
    }

    // Native modal dialogs live in the browser top layer, above SweetAlert.
    // Temporarily leave that layer so confirmation can receive focus and clicks.
    const parentDialog = form.closest("dialog[open]");
    const dialogScrollTop = parentDialog?.scrollTop ?? 0;
    const previousFocus = document.activeElement;
    if (parentDialog) parentDialog.close();
    let confirmed = false;
    try {
    const result = await Swal.fire({
      title: "Hapus data?",
      text: confirmationText,
      icon: "warning",
      showCancelButton: true,
      confirmButtonText: "Ya, hapus",
      cancelButtonText: "Batal",
      confirmButtonColor: "#ef4444",
      cancelButtonColor: "#64748b",
      reverseButtons: true,
      focusCancel: true,
      returnFocus: false,
    });
    confirmed = result.isConfirmed;
    } finally {
      if (!confirmed && parentDialog?.isConnected) {
        parentDialog.showModal();
        parentDialog.scrollTop = dialogScrollTop;
        previousFocus?.focus({ preventScroll: true });
      }
    }
    if (confirmed) form.submit();
  });
});

document.querySelectorAll("[data-edit-role], [data-edit-permission], [data-edit-user], [data-edit-store], [data-edit-aspect], [data-edit-criterion], [data-edit-rule], [data-edit-organization], [data-edit-employee], [data-edit-profile], [data-edit-assignment], [data-edit-reporting]").forEach((button) => {
  button.title = "Edit";
});

if (["/master/employees", "/master/employee-assignments"].includes(window.location.pathname)) {
  const table = document.querySelector("[data-filter-table] table");
  const heading = table?.querySelector("thead tr");
  if (table && heading && !heading.querySelector("[data-generated-number-heading]")) {
    const th = document.createElement("th");
    th.dataset.generatedNumberHeading = "";
    th.className = "w-16 px-5 py-3 text-center";
    th.textContent = "No.";
    heading.prepend(th);
    table.querySelectorAll("[data-filter-row]").forEach((row) => {
      const td = document.createElement("td");
      td.className = "px-5 py-4 text-center";
      td.innerHTML = '<span data-row-number class="inline-grid size-7 place-items-center rounded-lg bg-slate-100 text-xs font-bold text-slate-600"></span>';
      row.prepend(td);
    });
    table.querySelectorAll("td[colspan]").forEach((cell) => {
      const colspan = Number.parseInt(cell.getAttribute("colspan") ?? "", 10);
      if (Number.isFinite(colspan)) cell.setAttribute("colspan", String(colspan + 1));
    });
  }
}

document.querySelectorAll("[data-access-filter]").forEach((filter) => {
  const nextElement = filter.nextElementSibling;
  const table = filter.dataset.filterTarget
    ? document.getElementById(filter.dataset.filterTarget)
    : nextElement?.matches("[data-filter-table]")
    ? nextElement
    : filter.parentElement?.querySelector("[data-filter-table]");
  if (!table?.matches("[data-filter-table]")) return;

  const search = filter.querySelector("[data-filter-search]");
  const guard = filter.querySelector("[data-filter-guard]");
  const store = filter.querySelector("[data-filter-store]");
  const extra = filter.querySelector("[data-filter-extra]");
  const department = filter.querySelector("[data-filter-department]");
  const status = filter.querySelector("[data-filter-status]");
  const employment = filter.querySelector("[data-filter-employment]");
  const level = filter.querySelector("[data-filter-level]");
  const company = filter.querySelector("[data-filter-company]");
  const role = filter.querySelector("[data-filter-role]");
  const questionGroup = filter.querySelector("[data-filter-question-group]");
  if (questionGroup) {
    const selectedGroup = new URLSearchParams(window.location.search).get("group_id");
    if ([...questionGroup.options].some(option => option.value === selectedGroup)) questionGroup.value = selectedGroup;
  }
  const supervisor = filter.querySelector("[data-filter-supervisor]");
  const count = filter.querySelector("[data-filter-count]");
  const rows = [...table.querySelectorAll("[data-filter-row]")];
  const empty = table.querySelector("[data-filter-empty]");
  const findingsSort = filter.dataset.sortFindings === "true" ? table.querySelector('[data-sort-findings]') : null;
  let findingsDirection = 0;
  let numericSortKey = null;
  let numericSortDirection = 1;
  const numericSortButtons = filter.dataset.numericSort === 'true' ? [...table.querySelectorAll('[data-sort-number]')] : [];
  numericSortButtons.forEach(button => button.addEventListener('click', () => {
    const key = button.dataset.sortNumber;
    numericSortDirection = numericSortKey === key ? -numericSortDirection : 1;
    numericSortKey = key;
    findingsDirection = 0;
    numericSortButtons.forEach(control => {
      const active = control === button;
      control.closest('th').setAttribute('aria-sort', active ? (numericSortDirection === 1 ? 'ascending' : 'descending') : 'none');
      control.querySelector('i').className = active
        ? `fa-solid ${numericSortDirection === 1 ? 'fa-arrow-up-short-wide' : 'fa-arrow-down-wide-short'} text-orange-500`
        : 'fa-solid fa-sort text-slate-400';
    });
    const orderLabel = button.dataset.sortType === 'date'
      ? (numericSortDirection === 1 ? 'tanggal mulai terlama ke terbaru' : 'tanggal mulai terbaru ke terlama')
      : (numericSortDirection === 1 ? 'kecil ke besar' : 'besar ke kecil');
    button.setAttribute('aria-label', `${button.dataset.sortLabel}: ${orderLabel}. Klik untuk membalik urutan.`);
    applyAccessFilter(true);
  }));
  findingsSort?.addEventListener('click', () => {
    numericSortKey = null;
    findingsDirection = findingsDirection === 1 ? -1 : 1;
    const ascending = findingsDirection === 1;
    findingsSort.closest('th').setAttribute('aria-sort', ascending ? 'ascending' : 'descending');
    findingsSort.setAttribute('aria-label', `Jumlah temuan: ${ascending ? 'sedikit ke banyak' : 'banyak ke sedikit'}. Klik untuk membalik urutan.`);
    findingsSort.querySelector('i').className = `fa-solid ${ascending ? 'fa-arrow-up-short-wide' : 'fa-arrow-down-wide-short'} text-orange-500`;
    applyAccessFilter(true);
  });
  const previousSection = table.previousElementSibling;
  const mobileList = previousSection?.querySelector("[data-filter-row]") ? previousSection : null;
  const mobileRows = [...mobileList?.querySelectorAll("[data-filter-row]") ?? []];
  const mobileEmpty = mobileList?.querySelector("[data-filter-empty]");
  let pageSize = 25;
  let currentPage = 1;
  let showAllRows = filter.dataset.showAll === "true";
  const showAllControl = filter.querySelector("[data-filter-show-all]");
  const showAllLabel = showAllControl?.querySelector("[data-filter-show-all-label]") ?? showAllControl;
  if (showAllControl && showAllRows) {
    showAllControl.setAttribute("aria-pressed", "true");
    showAllLabel.textContent = "Gunakan pagination";
  }
  showAllControl?.addEventListener("click", () => {
    showAllRows = !showAllRows;
    showAllControl.setAttribute("aria-pressed", String(showAllRows));
    showAllLabel.textContent = showAllRows ? "Gunakan pagination" : "Tampilkan semua data";
    applyAccessFilter(true);
  });

  const paginationTarget = filter.dataset.paginationTarget
    ? document.getElementById(filter.dataset.paginationTarget) : null;
  const pagination = paginationTarget ?? document.createElement("nav");
  pagination.setAttribute("aria-label", "Navigasi halaman tabel");
  pagination.className = "mt-4 flex flex-col gap-3 rounded-2xl border border-slate-200 bg-white px-4 py-3 shadow-sm sm:flex-row sm:items-center sm:justify-between";
  if (!paginationTarget) {
    pagination.innerHTML = '<p data-pagination-info class="text-center text-xs text-slate-500 sm:text-left"></p><div data-pagination-buttons class="flex flex-wrap items-center justify-center gap-1.5"></div>';
    table.insertAdjacentElement("afterend", pagination);
  }
  const paginationInfo = pagination.querySelector("[data-pagination-info]");
  const paginationButtons = pagination.querySelector("[data-pagination-buttons]");
  const pageSizeControl = pagination.querySelector("[data-page-size]");
  pageSizeControl?.addEventListener("change", () => {
    const requested = Number(pageSizeControl.value);
    pageSize = [10,25,50,100].includes(requested) ? requested : 25;
    applyAccessFilter(true);
  });

  const existingOptions = new Set([...guard?.options ?? []].map((option) => option.value));
  [...new Set(rows.map((row) => row.dataset.filterGuard).filter((value) => value && !existingOptions.has(value)))]
    .sort((left, right) => left.localeCompare(right))
    .forEach((value) => guard?.add(new Option(value, value)));

  const populateFilterOptions = (select, dataKey) => {
    if (!select) return;
    const existing = new Set([...select.options].map((option) => option.value));
    [...new Set(rows.map((row) => row.dataset[dataKey]).filter((value) => value && !existing.has(value)))]
      .sort((left, right) => left.localeCompare(right))
      .forEach((value) => select.add(new Option(value, value)));
  };
  populateFilterOptions(extra, "filterExtra");
  populateFilterOptions(store, "filterStore");
  populateFilterOptions(department, "filterDepartment");
  populateFilterOptions(status, "filterStatus");
  populateFilterOptions(level, "filterLevel");
  if (supervisor?.matches("select")) populateFilterOptions(supervisor, "filterSupervisor");

  const extraDependsOnDepartment = extra?.getAttribute("aria-label") === "Filter jabatan";
  const updateDependentExtra = () => {
    if (!extraDependsOnDepartment || !extra) return;
    const selectedDepartment = department?.value ?? "";
    const available = new Set(rows
      .filter((row) => !selectedDepartment || row.dataset.filterDepartment === selectedDepartment)
      .map((row) => row.dataset.filterExtra)
      .filter(Boolean));
    [...extra.options].slice(1).forEach((option) => {
      const visible = !selectedDepartment || available.has(option.value);
      option.hidden = !visible;
      option.disabled = !visible;
    });
    if (extra.value && !available.has(extra.value)) extra.value = "";
  };
  updateDependentExtra();

  function renderPagination(totalItems, totalPages) {
    const start = totalItems === 0 ? 0 : showAllRows ? 1 : ((currentPage - 1) * pageSize) + 1;
    const end = showAllRows ? totalItems : Math.min(currentPage * pageSize, totalItems);
    if (paginationInfo) paginationInfo.textContent = `Menampilkan ${start}–${end} dari ${totalItems} data`;
    if (!paginationButtons) return;
    paginationButtons.replaceChildren();
    paginationButtons.hidden = showAllRows;
    if (showAllRows) return;

    const makeButton = (label, page, options = {}) => {
      const button = document.createElement("button");
      button.type = "button";
      button.disabled = options.disabled ?? false;
      button.setAttribute("aria-label", options.ariaLabel ?? `Halaman ${page}`);
      if (options.current) button.setAttribute("aria-current", "page");
      button.className = options.current
        ? "grid min-w-9 place-items-center rounded-lg bg-orange-500 px-2.5 py-2 text-xs font-bold text-white shadow-sm"
        : "grid min-w-9 place-items-center rounded-lg border border-slate-200 bg-white px-2.5 py-2 text-xs font-bold text-slate-600 transition hover:border-orange-200 hover:bg-orange-50 hover:text-orange-700 disabled:cursor-not-allowed disabled:opacity-40";
      button.innerHTML = label;
      button.addEventListener("click", () => { currentPage = page; applyAccessFilter(false); });
      return button;
    };

    paginationButtons.append(makeButton('<i class="fa-solid fa-chevron-left" aria-hidden="true"></i>', Math.max(1, currentPage - 1), { disabled: currentPage === 1, ariaLabel: "Halaman sebelumnya" }));
    const pages = [];
    for (let page = 1; page <= totalPages; page += 1) {
      if (page === 1 || page === totalPages || Math.abs(page - currentPage) <= 1) pages.push(page);
    }
    let previousPage = 0;
    pages.forEach((page) => {
      if (page - previousPage > 1) {
        const separator = document.createElement("span");
        separator.className = "px-1 text-xs text-slate-400";
        separator.textContent = "…";
        paginationButtons.append(separator);
      }
      paginationButtons.append(makeButton(String(page), page, { current: page === currentPage }));
      previousPage = page;
    });
    paginationButtons.append(makeButton('<i class="fa-solid fa-chevron-right" aria-hidden="true"></i>', Math.min(totalPages, currentPage + 1), { disabled: currentPage === totalPages, ariaLabel: "Halaman berikutnya" }));
  }

  function applyAccessFilter(resetPage = false) {
    if (resetPage) currentPage = 1;
    const query = search?.value.trim().toLowerCase() ?? "";
    const selectedGuard = guard?.value ?? "";
    const selectedExtra = extra?.value ?? "";
    const selectedDepartment = department?.value ?? "";
    const selectedStatus = status?.value ?? "";
    const selectedSupervisor = supervisor?.value.trim().toLowerCase() ?? "";
    const filteredRows = rows.filter((row) => {
      const matchesSearch = (row.dataset.filterSearch ?? "").toLowerCase().includes(query);
      const matchesGuard = !selectedGuard || row.dataset.filterGuard === selectedGuard;
      const matchesStore = !store?.value || row.dataset.filterStore === store.value;
      const matchesExtra = !selectedExtra || row.dataset.filterExtra === selectedExtra;
      const matchesDepartment = !selectedDepartment || row.dataset.filterDepartment === selectedDepartment;
      const matchesStatus = !selectedStatus || row.dataset.filterStatus === selectedStatus;
      const matchesSupervisor = !selectedSupervisor || (row.dataset.filterSupervisor ?? "").toLowerCase().includes(selectedSupervisor);
      const matchesEmployment = !employment?.value || row.dataset.filterEmployment === employment.value;
      const matchesLevel = !level?.value || row.dataset.filterLevel === level.value;
      const matchesQuestionGroup = !questionGroup?.value || row.dataset.filterQuestionGroup === questionGroup.value;
      const matchesCompany = !company?.value || row.dataset.filterCompany === company.value;
      const matchesRole = !role?.value || (row.dataset.filterRole ?? "").split(",").some(name => name.trim() === role.value);
      return matchesRole && matchesCompany && matchesStore && matchesQuestionGroup && matchesEmployment && matchesLevel && matchesSearch && matchesGuard && matchesExtra && matchesDepartment && matchesStatus && matchesSupervisor;
    });
    if (findingsDirection || numericSortKey) {
      filteredRows.sort((left, right) => {
        const key = numericSortKey ?? 'findingsCount';
        const a = left.dataset[key], b = right.dataset[key];
        if (a === '' && b !== '') return 1;
        if (b === '' && a !== '') return -1;
        const isDate = numericSortButtons.some(button => button.dataset.sortNumber === key && button.dataset.sortType === 'date');
        const difference = isDate ? (a ?? '').localeCompare(b ?? '') : Number(a) - Number(b);
        return difference * (numericSortKey ? numericSortDirection : findingsDirection) || rows.indexOf(left) - rows.indexOf(right);
      });
      filteredRows.forEach(row => row.parentElement.insertBefore(row, empty));
    }
    const totalPages = showAllRows ? 1 : Math.max(1, Math.ceil(filteredRows.length / pageSize));
    currentPage = Math.min(currentPage, totalPages);
    const pageStart = (currentPage - 1) * pageSize;
    const pageRows = new Set(showAllRows ? filteredRows : filteredRows.slice(pageStart, pageStart + pageSize));
    rows.forEach((row) => row.classList.toggle("hidden", !pageRows.has(row)));
    const visibleIndexes = new Set(rows.flatMap((row, index) => pageRows.has(row) ? [index] : []));
    mobileRows.forEach((row, index) => row.classList.toggle("hidden", !visibleIndexes.has(index)));
    filteredRows.forEach((row, index) => {
      const number = row.querySelector("[data-row-number]") ?? (mobileRows.length > 0 ? row.cells?.[0] : null);
      if (number) number.textContent = String(index + 1);
      const mobileRow = mobileRows[rows.indexOf(row)];
      const mobileNumber = mobileRow?.querySelector("[data-row-number]") ?? mobileRow?.querySelector(".flex > span:first-child");
      if (mobileNumber) mobileNumber.textContent = String(index + 1);
    });

    if (count) count.textContent = `${filteredRows.length} data`;
    table.querySelectorAll("[data-filter-export]").forEach(link => {
      const url = new URL(link.href, window.location.href);
      const values = { search: search?.value.trim() ?? "", store: store?.value ?? "", position: guard?.value ?? "", status: status?.value ?? "", result: extra?.value ?? "" };
      if (link.dataset?.exportSort === "true") {
        values.sort = numericSortKey ?? "";
        values.direction = numericSortKey ? (numericSortDirection === 1 ? "asc" : "desc") : "";
      }
      Object.entries(values).forEach(([key,value]) => {
        if (value) url.searchParams.set(key,value);
        else url.searchParams.delete(key);
      });
      link.href = url.toString();
    });
    empty?.classList.toggle("hidden", filteredRows.length !== 0 || rows.length === 0);
    mobileEmpty?.classList.toggle("hidden", filteredRows.length !== 0 || mobileRows.length === 0);
    renderPagination(filteredRows.length, totalPages);
  }

  search?.addEventListener("input", () => applyAccessFilter(true));
  guard?.addEventListener("change", () => applyAccessFilter(true));
  store?.addEventListener("change", () => applyAccessFilter(true));
  extra?.addEventListener("change", () => applyAccessFilter(true));
  department?.addEventListener("change", () => {
    updateDependentExtra();
    applyAccessFilter(true);
  });
  questionGroup?.addEventListener("change", () => {
    const url = new URL(window.location.href);
    if (questionGroup.value) url.searchParams.set("group_id", questionGroup.value);
    else url.searchParams.delete("group_id");
    history.replaceState(null, "", url);
    applyAccessFilter(true);
  });
  employment?.addEventListener("change", () => applyAccessFilter(true));
  level?.addEventListener("change", () => applyAccessFilter(true));
  company?.addEventListener("change", () => applyAccessFilter(true));
  role?.addEventListener("change", () => applyAccessFilter(true));
  status?.addEventListener("change", () => applyAccessFilter(true));
  supervisor?.addEventListener(supervisor.matches("select") ? "change" : "input", () => applyAccessFilter(true));
  filter.querySelector("[data-filter-reset]")?.addEventListener("click", () => {
    [search, guard, store, extra, department, status, employment, level, company, role, supervisor, questionGroup].forEach(control => {
      if (control) control.value = "";
    });
    updateDependentExtra();
    if (questionGroup) {
      const url = new URL(window.location.href);
      url.searchParams.delete("group_id");
      history.replaceState(null, "", url);
    }
    applyAccessFilter(true);
  });
  applyAccessFilter();
});

document.querySelectorAll("[data-permission-select]").forEach((button) => {
  button.addEventListener("click", () => {
    const checked = button.dataset.permissionSelect === "all";
    document.querySelectorAll('input[name="permission_ids"]').forEach((input) => { input.checked = checked; });
    updatePermissionCounters();
  });
});

function updatePermissionCounters() {
  const inputs = [...document.querySelectorAll('input[name="permission_ids"]')];
  const total = inputs.filter((input) => input.checked).length;
  const totalElement = document.getElementById("assignedPermissionCount");
  if (totalElement) totalElement.textContent = String(total);

  document.querySelectorAll("[data-permission-group]").forEach((group) => {
    const assigned = [...group.querySelectorAll('input[name="permission_ids"]')].filter((input) => input.checked).length;
    const counter = group.querySelector("[data-group-assigned]");
    if (counter) counter.textContent = String(assigned);
  });
}

document.querySelectorAll('input[name="permission_ids"]').forEach((input) => {
  input.addEventListener("change", updatePermissionCounters);
});

document.querySelectorAll("[data-group-select]").forEach((button) => {
  button.addEventListener("click", () => {
    const group = button.closest("[data-permission-group]");
    const checked = button.dataset.groupSelect === "all";
    group?.querySelectorAll('input[name="permission_ids"]').forEach((input) => { input.checked = checked; });
    updatePermissionCounters();
  });
});

document.getElementById("permissionSearch")?.addEventListener("input", (event) => {
  const query = event.target.value.trim().toLowerCase();
  let visibleTotal = 0;
  document.querySelectorAll("[data-permission-group]").forEach((group) => {
    let groupVisible = 0;
    group.querySelectorAll("[data-permission-item]").forEach((item) => {
      const visible = (item.dataset.search ?? "").toLowerCase().includes(query);
      item.classList.toggle("hidden", !visible);
      if (visible) groupVisible += 1;
    });
    group.classList.toggle("hidden", groupVisible === 0);
    visibleTotal += groupVisible;
  });
  document.getElementById("permissionEmpty")?.classList.toggle("hidden", visibleTotal !== 0);
});

const profileMenuButton = document.querySelector("[data-profile-menu-button]");
const profileMenu = document.querySelector("[data-profile-menu]");
const notificationWrapper = document.querySelector("[data-notification-wrapper]");
const notificationButton = document.querySelector("[data-notification-button]");
const notificationMenu = document.querySelector("[data-notification-menu]");

notificationWrapper?.addEventListener("toggle", () => {
  if (!notificationWrapper.open) return;
  profileMenu?.classList.add("hidden");
  profileMenuButton?.setAttribute("aria-expanded", "false");
});

document.querySelector("[data-notification-read-all]")?.addEventListener("click", () => {
  document.querySelectorAll("[data-notification-dot]").forEach((dot) => dot.classList.add("hidden"));
  document.querySelector("[data-notification-badge]")?.classList.add("hidden");
  showDashboardToast("Semua notifikasi ditandai sudah dibaca.");
});

profileMenuButton?.addEventListener("click", (event) => {
  event.stopPropagation();
  const opening = profileMenu?.classList.contains("hidden");
  profileMenu?.classList.toggle("hidden", !opening);
  profileMenuButton.setAttribute("aria-expanded", String(opening));
  notificationWrapper?.removeAttribute("open");
});

document.addEventListener("click", (event) => {
  if (profileMenu && profileMenuButton && !profileMenu.contains(event.target) && !profileMenuButton.contains(event.target)) {
    profileMenu.classList.add("hidden");
    profileMenuButton.setAttribute("aria-expanded", "false");
  }
  if (notificationWrapper && !notificationWrapper.contains(event.target)) notificationWrapper.removeAttribute("open");
});

document.querySelectorAll("[data-edit-category]").forEach((button) => {
  button.textContent = "";
  button.title = "Edit kategori";
  button.setAttribute("aria-label", "Edit kategori");
  button.classList.remove("px-3", "py-2");
  button.classList.add("grid", "size-9", "cursor-pointer", "place-items-center", "p-0");
  const icon = document.createElement("i");
  icon.className = "fa-solid fa-pen";
  icon.setAttribute("aria-hidden", "true");
  button.append(icon);
  button.addEventListener("click", () => {
    const dialog = document.querySelector("#editCategoryDialog");
    const form = document.querySelector("#editCategoryForm");
    if (!dialog || !form) return;
    form.action = `/master/assessment-result-categories/${button.dataset.id}/update`;
    form.elements.name.value = button.dataset.name ?? "";
    form.elements.minimum_score.value = button.dataset.minimum ?? "";
    form.elements.maximum_score.value = button.dataset.maximum ?? "";
    form.elements.deduction_percentage.value = button.dataset.deduction ?? "";
    form.elements.sort_order.value = button.dataset.order ?? "";
    form.elements.is_active.checked = button.dataset.active === "true";
    dialog.showModal();
  });
});

document.querySelectorAll("[data-edit-rubric]").forEach((button) => {
  button.addEventListener("click", () => {
    const dialog = document.querySelector("#editRubricDialog");
    const form = document.querySelector("#editRubricForm");
    if (!dialog || !form) return;
    form.action = `/master/assessment-rubrics/${button.dataset.id}/update`;
    form.elements.position_id.value = button.dataset.positionId ?? "";
    form.elements.month_from.value = button.dataset.monthFrom ?? "";
    form.elements.month_to.value = button.dataset.monthTo ?? "";
    form.elements.is_active.checked = button.dataset.active === "true";
    dialog.showModal();
  });
});

document.querySelectorAll('form[action^="/master/assessment-result-categories/"][action$="/delete"] button').forEach((button) => {
  button.textContent = "";
  button.title = "Hapus kategori";
  button.setAttribute("aria-label", "Hapus kategori");
  button.classList.remove("px-3", "py-2");
  button.classList.add("grid", "size-9", "cursor-pointer", "place-items-center", "p-0");
  const icon = document.createElement("i");
  icon.className = "fa-solid fa-trash";
  icon.setAttribute("aria-hidden", "true");
  button.append(icon);
});

const assessmentCategoryNodes = [...document.querySelectorAll("[data-result-category]")];
if (assessmentCategoryNodes.length) {
  const categoryHeading = [...document.querySelectorAll("h2")].find((item) => item.textContent.includes("Keterangan hasil penilaian"));
  const categoryGrid = categoryHeading?.parentElement?.querySelector(".mt-3.grid");
  if (categoryGrid) {
    categoryGrid.replaceChildren(...assessmentCategoryNodes.map((item, index) => {
      const entry = document.createElement("span");
      const number = document.createElement("strong");
      number.textContent = `${index + 1}. `;
      const detail = document.createElement("small");
      detail.textContent = `${Number(item.dataset.minimum).toFixed(2)}–${Number(item.dataset.maximum).toFixed(2)} · Potongan ${Number(item.dataset.deduction).toFixed(0)}%`;
      entry.append(number, document.createTextNode(item.dataset.name ?? ""), document.createElement("br"), detail);
      return entry;
    }));
  }
}

if (["/master/assessment-criteria", "/master/assessment-score-rules"].includes(window.location.pathname)) {
  document.querySelectorAll("th, label, option, [aria-label]").forEach((element) => {
    if (element.childElementCount === 0 && element.textContent) {
      element.textContent = element.textContent
        .replaceAll("Semua bagian", "Semua jabatan")
        .replaceAll("Pilih bagian", "Pilih jabatan")
        .replaceAll("Pilih bagian dan periode", "Pilih jabatan dan periode")
        .replaceAll("Pilih bagian, periode, dan aspek", "Pilih jabatan, periode, dan aspek")
        .replaceAll("Bagian / Periode", "Jabatan / Periode")
        .replace(/^Bagian$/, "Jabatan");
    }
    const label = element.getAttribute("aria-label");
    if (label) element.setAttribute("aria-label", label.replaceAll("bagian", "jabatan").replaceAll("Bagian", "Jabatan"));
  });
  document.querySelectorAll('select[name="department_id"]').forEach((select) => {
    const label = select.closest("label");
    if (label?.firstChild?.nodeType === Node.TEXT_NODE) label.firstChild.textContent = "Jabatan";
  });
  document.querySelectorAll("[data-rule-rubric]").forEach((select) => {
    const label = select.closest("label");
    if (label?.firstChild?.nodeType === Node.TEXT_NODE) label.firstChild.textContent = "Jabatan / Periode";
  });
}

if (window.location.pathname === "/placement-change-requests") {
  document.querySelector("table")?.closest("section")?.classList.add("hidden", "md:block");
  document.querySelectorAll('select[name="employee_id"] option').forEach((option) => {
    if (option.textContent.trim() === "Pilih bawahan") option.textContent = "Pilih karyawan";
  });
}

if (window.location.pathname === "/my-team") document.querySelector("[data-filter-count]")?.classList.add("hidden");


// Open the add-question form with the originating group's existing settings.
if (window.location.pathname === "/master/assessment-criteria") {
  const params = new URLSearchParams(window.location.search);
  const groupID = params.get("group_id");
  const dialog = document.getElementById("createCriterionDialog");
  const form = dialog?.querySelector("form");
  const groupSelect = form?.elements.question_group_id;
  if (params.get("action") === "create" && groupID && groupSelect &&
      [...groupSelect.options].some(option => option.value === groupID)) {
    groupSelect.value = groupID;
    const records = [...document.querySelectorAll("[data-criterion-position-directory] [data-question-group-id]")]
      .filter(record => record.dataset.questionGroupId === groupID);
    const positions = new Set(records.flatMap(record => record.dataset.positionIds.split(",")));
    [...form.elements.position_ids.options].forEach(option => option.selected = positions.has(option.value));
    const statuses = [...new Set(records.map(record => record.dataset.employmentStatus).filter(Boolean))];
    if (statuses.length === 1) form.elements.employment_status.value = statuses[0];
    dialog.showModal();
    form.elements.description.focus();
    params.delete("action");
    history.replaceState(null, "", window.location.pathname + "?" + params.toString());
  }
}

document.querySelectorAll("[data-employee-chart]").forEach(chart => {
  const records=[...chart.querySelectorAll("[data-chart-point]")].sort((a,b)=>Number(a.dataset.month)-Number(b.dataset.month)||a.dataset.date.localeCompare(b.dataset.date));
  const keyFor=q=>JSON.stringify([q.dataset.criterion,q.dataset.question]);
  const questions=new Map();
  records.forEach(r=>r.querySelectorAll("[data-question-point]").forEach(q=>{if(!questions.has(keyFor(q)))questions.set(keyFor(q),q.dataset);}));
  const palette=["#ea580c","#2563eb","#059669","#7c3aed","#db2777","#0891b2","#a16207","#475569","#dc2626","#4f46e5"];
  const entries=[...questions].map(([key,q],i)=>({key,q,color:palette[i%palette.length],visible:true}));
  const legend=chart.querySelector("[data-chart-legend]"),canvas=chart.querySelector("[data-chart-canvas]");
  const text=(tag,cls,value)=>{const n=document.createElement(tag);n.className=cls;n.textContent=value;return n;};
  const render=()=>{
    canvas.replaceChildren();
    const width=Math.max(480,records.length*60),height=210,left=35,right=width-20,top=20,bottom=150;
    const svg=document.createElementNS("http://www.w3.org/2000/svg","svg");
    svg.setAttribute("viewBox","0 0 "+width+" "+height);svg.setAttribute("role","img");
    svg.setAttribute("aria-label","Perkembangan skor seluruh pertanyaan per bulan pelatihan. Setiap warna mewakili satu pertanyaan.");
    svg.style.width="100%";svg.style.minWidth="360px";svg.style.maxHeight="210px";
    const el=(tag,attrs,label,parent=svg)=>{const n=document.createElementNS(svg.namespaceURI,tag);Object.entries(attrs).forEach(([k,v])=>n.setAttribute(k,String(v)));if(label!==undefined)n.textContent=label;parent.append(n);return n;};
    const y=score=>bottom-(score-1)*(bottom-top)/4;
    const months=records.map(r=>Number(r.dataset.month)),min=Math.min(...months),max=Math.max(...months);
    const x=month=>max===min?(left+right)/2:left+(month-min)/(max-min)*(right-left);
    for(let s=1;s<=5;s++){el("line",{x1:left,y1:y(s),x2:right,y2:y(s),stroke:"#e2e8f0","stroke-dasharray":"4 4"});el("text",{x:25,y:y(s)+4,fill:"#94a3b8","font-size":11},s);}
    [...new Set(months)].forEach(m=>{el("text",{x:x(m),y:177,"text-anchor":"middle",fill:"#64748b","font-size":10},"Bulan "+m);});
    el("text",{x:(left+right)/2,y:202,"text-anchor":"middle",fill:"#94a3b8","font-size":9},"Bulan pelatihan · skala nilai 1–5");
    entries.filter(e=>e.visible).forEach((entry,index)=>{
      const layer=el("g",{"data-series":entry.key});
      let segment=[];
      const flush=()=>{if(segment.length>1)el("polyline",{points:segment.join(" "),fill:"none",stroke:entry.color,"stroke-width":2.5,"stroke-linejoin":"round","stroke-dasharray":index%3===0?"":index%3===1?"7 3":"2 3"},undefined,layer);segment=[];};
      const dots=[];
      records.forEach(r=>{
        const q=[...r.querySelectorAll("[data-question-point]")].find(q=>keyFor(q)===entry.key);
        const v=q?.dataset.score,score=v===undefined||v===""?null:Number(v);
        if(score===null||!Number.isFinite(score)){flush();return;}
        const cx=x(Number(r.dataset.month)),cy=y(score);
        segment.push(cx+","+cy);dots.push({r,score,cx,cy});
      });flush();
      dots.forEach(({r,score,cx,cy})=>{
        const circle=el("circle",{cx,cy,r:4,fill:entry.color,stroke:"white","stroke-width":1,tabindex:0},undefined,layer);
        el("title",{},entry.q.question+" · Bulan "+r.dataset.month+" · "+r.dataset.date+" · Nilai "+score+" · "+r.dataset.period,circle);
        circle.addEventListener("focus",()=>{chart.querySelector("[data-chart-info]").textContent=entry.q.question+" — Bulan "+r.dataset.month+": nilai "+score;});
        circle.addEventListener("mouseenter",()=>{chart.querySelector("[data-chart-info]").textContent=entry.q.question+" — Bulan "+r.dataset.month+": nilai "+score+" ("+r.dataset.date+")";});
      });
    });
    canvas.append(svg);
  };
  entries.forEach((entry,i)=>{
    const button=text("button","flex cursor-pointer items-start gap-2 rounded-xl border border-slate-200 bg-white p-3 text-left text-xs leading-5 text-slate-600 hover:bg-slate-50","");
    button.type="button";button.setAttribute("aria-pressed","true");
    const dot=text("span","mt-1 size-2.5 shrink-0 rounded-full","");dot.style.backgroundColor=entry.color;
    button.append(dot,text("span","",String(i+1)+". "+entry.q.question));
    button.addEventListener("click",()=>{entry.visible=!entry.visible;button.setAttribute("aria-pressed",String(entry.visible));button.classList.toggle("opacity-40",!entry.visible);render();});
    legend.append(button);
  });
  chart.querySelector("[data-chart-show-all]")?.addEventListener("click",()=>{
    entries.forEach(e=>e.visible=true);legend.querySelectorAll("button").forEach(b=>{b.setAttribute("aria-pressed","true");b.classList.remove("opacity-40");});render();
  });
  if(!records.length){canvas.textContent="Belum ada data penilaian.";return;}
  render();
});

document.querySelectorAll("[data-employee-chart]").forEach(panel=>{
  const points=[...panel.querySelectorAll("[data-chart-point]")].map(p=>p.dataset).sort((a,b)=>Number(a.month)-Number(b.month)||a.date.localeCompare(b.date));
  const canvas=panel.querySelector("[data-total-chart]");
  if(!canvas||!points.length)return;
  const width=Math.max(400,points.length*65),height=210,left=35,right=width-25,top=25,bottom=150;
  const maximum=Math.max(1,...points.map(p=>Number(p.maximum)||0),...points.map(p=>Number(p.total)||0));
  const months=points.map(p=>Number(p.month)),first=Math.min(...months),last=Math.max(...months);
  const x=m=>first===last?(left+right)/2:left+(m-first)/(last-first)*(right-left);
  const y=v=>bottom-v/maximum*(bottom-top);
  const svg=document.createElementNS("http://www.w3.org/2000/svg","svg");
  svg.setAttribute("viewBox","0 0 "+width+" "+height);svg.setAttribute("role","img");svg.setAttribute("aria-label","Total nilai berbobot per bulan pelatihan.");
  svg.style.width="100%";svg.style.minWidth="320px";svg.style.maxHeight="210px";
  const el=(tag,attrs,label,parent=svg)=>{const n=document.createElementNS(svg.namespaceURI,tag);Object.entries(attrs).forEach(([k,v])=>n.setAttribute(k,String(v)));if(label!==undefined)n.textContent=label;parent.append(n);return n;};
  for(let i=0;i<=4;i++){const v=maximum*i/4;el("line",{x1:left,y1:y(v),x2:right,y2:y(v),stroke:"#e2e8f0","stroke-dasharray":"4 4"});el("text",{x:2,y:y(v)+4,fill:"#94a3b8","font-size":9},Number(v.toFixed(1)));}
  el("polyline",{points:points.map(p=>x(Number(p.month))+","+y(Number(p.total))).join(" "),fill:"none",stroke:"#2563eb","stroke-width":2.5});
  points.forEach(p=>{
    const cx=x(Number(p.month)),cy=y(Number(p.total));
    const dot=el("circle",{cx,cy,r:4,fill:"#2563eb",stroke:"white","stroke-width":1,tabindex:0});
    el("title",{},p.date+" · Bulan "+p.month+" · Total "+p.total+" / "+p.maximum+" · "+p.period,dot);
    el("text",{x:cx,y:cy-10,"text-anchor":"middle",fill:"#2563eb","font-size":11,"font-weight":"bold"},Number(p.total).toFixed(2));
  });
  [...new Set(months)].forEach(m=>el("text",{x:x(m),y:178,"text-anchor":"middle",fill:"#64748b","font-size":9},"Bulan "+m));
  el("text",{x:(left+right)/2,y:202,"text-anchor":"middle",fill:"#94a3b8","font-size":9},"Total nilai × bobot");
  canvas.append(svg);
});

const employeeImportForm = document.querySelector("[data-employee-import-form]");
if (employeeImportForm) {
  const dialog = employeeImportForm.closest("dialog");
  const message = dialog.querySelector("[data-import-message]");
  const preview = dialog.querySelector("[data-import-preview]");
  const body = dialog.querySelector("[data-import-rows]");
  const save = dialog.querySelector("[data-import-save]");
  let ready = false;
  const show = (data) => {
    body.replaceChildren();
    for (const item of data.rows) {
      const tr = document.createElement("tr");
      for (const value of [item.line, item.number, item.name, item.result, item.detail]) {
        const td = document.createElement("td"); td.className = "px-3 py-2 align-top"; td.textContent = String(value ?? ""); tr.append(td);
      }
      body.append(tr);
    }
    preview.hidden = false;
    ready = data.rows.some(row => row.result === "Siap");
    save.disabled = !ready;
    const counts = data.rows.reduce((result,row) => { result[row.result] = (result[row.result] || 0) + 1; return result; }, {});
    message.textContent = Object.entries(counts).map(([status,count]) => count + " " + status.toLowerCase()).join(" ? ") + (data.created !== undefined ? " ? " + data.created + " karyawan ditambahkan" : "");
  };
  employeeImportForm.querySelector('[name="file"]').addEventListener("change", () => { preview.hidden = true; ready = false; save.disabled = true; message.textContent = ""; });
  const send = async (commit) => {
    if (!employeeImportForm.reportValidity()) return;
    const data = new FormData(employeeImportForm);
    if (commit) data.set("commit", "yes");
    message.textContent = commit ? "Menyimpan karyawan?" : "Memeriksa file?";
    save.disabled = true;
    try {
      const response = await fetch(employeeImportForm.action, { method: "POST", body: data, headers: { Accept: "application/json" } });
      const result = await response.json();
      if (!response.ok) throw new Error(result.error || "Impor gagal.");
      show(result);
      if (commit) { ready = false; save.disabled = true; message.textContent += " ? Muat ulang halaman untuk melihat data terbaru."; }
    } catch (error) { message.textContent = error.message; save.disabled = !ready; }
  };
  employeeImportForm.addEventListener("submit", event => { event.preventDefault(); send(false); });
  save.addEventListener("click", () => { if (ready) send(true); });
}

const swapDialog = document.getElementById("swapSupervisorDialog");
const placementDialog = document.getElementById("createPlacementRequest");
placementDialog?.querySelectorAll("[data-placement-picker]").forEach((picker) => {
  const search = picker.querySelector("[data-placement-search]");
  const hidden = picker.querySelector("[data-placement-id]");
  const list = picker.querySelector("[data-placement-options]");
  const options = [...picker.querySelectorAll("[data-placement-option]")];
  const empty = picker.querySelector("[data-placement-empty]");
  const close = () => { list.hidden = true; search.setAttribute("aria-expanded", "false"); };
  const update = () => {
    const query = search.value.trim().toLocaleLowerCase("id-ID");
    let matches = 0;
    options.forEach((option) => {
      option.hidden = !option.dataset.label.toLocaleLowerCase("id-ID").includes(query);
      if (!option.hidden) matches++;
    });
    empty.hidden = matches > 0;
  };
  const open = () => { update(); list.hidden = false; search.setAttribute("aria-expanded", "true"); };
  search.addEventListener("focus", open);
  search.addEventListener("input", () => { hidden.value = ""; search.setCustomValidity(""); open(); });
  options.forEach((option) => option.addEventListener("click", () => {
    search.value = option.dataset.label;
    hidden.value = option.dataset.id;
    search.setCustomValidity("");
    search.focus({ preventScroll: true });
    close();
  }));
  search.addEventListener("keydown", (event) => {
    if (event.key === "Escape") close();
    if (event.key === "ArrowDown" && !list.hidden) {
      const first = options.find((option) => !option.hidden);
      if (first) { event.preventDefault(); first.focus(); }
    }
  });
  list.addEventListener("keydown", (event) => {
    if (event.key === "Escape") { close(); search.focus(); }
    if (event.key === "ArrowDown" || event.key === "ArrowUp") {
      const visible = options.filter((option) => !option.hidden);
      const next = visible[visible.indexOf(document.activeElement) + (event.key === "ArrowDown" ? 1 : -1)];
      if (next) { event.preventDefault(); next.focus(); }
    }
  });
  document.addEventListener("pointerdown", (event) => { if (!picker.contains(event.target)) close(); });
});
placementDialog?.querySelector("form")?.addEventListener("submit", (event) => {
  for (const picker of placementDialog.querySelectorAll("[data-placement-picker]")) {
    if (picker.querySelector("[data-placement-id]").value) continue;
    event.preventDefault();
    const search = picker.querySelector("[data-placement-search]");
    search.setCustomValidity("Pilih salah satu hasil pencarian.");
    search.reportValidity();
    search.focus();
    break;
  }
});
document.querySelector('[data-open-dialog="swapSupervisorDialog"]')?.addEventListener("click", () => {
  const input = swapDialog?.querySelector('[name="effective_date"]');
  if (!input) return;
  const parts = Object.fromEntries(new Intl.DateTimeFormat("en-US", { timeZone: "Asia/Jakarta", year: "numeric", month: "2-digit", day: "2-digit" }).formatToParts(new Date()).map(part => [part.type, part.value]));
  input.value = `${parts.year}-${parts.month}-${parts.day}`;
});
swapDialog?.querySelectorAll("[data-swap-picker]").forEach(picker => {
  const search = picker.querySelector("[data-swap-search]");
  const hidden = picker.querySelector("[data-swap-id]");
  const list = picker.querySelector("[data-swap-options]");
  const options = [...picker.querySelectorAll("[data-swap-option]")];
  const empty = picker.querySelector("[data-swap-empty]");
  const update = () => {
    const query = search.value.trim().toLocaleLowerCase("id-ID");
    let matches = 0;
    options.forEach(option => {
      const visible = option.dataset.label.toLocaleLowerCase("id-ID").includes(query);
      option.hidden = !visible;
      if (visible) matches++;
    });
    empty.hidden = matches !== 0;
  };
  search.addEventListener("focus", () => { if (hidden.value) return; update(); list.hidden = false; search.setAttribute("aria-expanded", "true"); });
  search.addEventListener("input", () => { hidden.value = ""; search.setCustomValidity(""); update(); list.hidden = false; search.setAttribute("aria-expanded", "true"); });
  options.forEach(option => option.addEventListener("click", () => {
    search.value = option.dataset.label;
    hidden.value = option.dataset.id;
    search.setCustomValidity("");
    list.hidden = true;
    search.setAttribute("aria-expanded", "false");
    search.focus({ preventScroll: true });
  }));
  document.addEventListener("pointerdown", event => { if (!picker.contains(event.target)) { list.hidden = true; search.setAttribute("aria-expanded", "false"); } });
  search.addEventListener("keydown", event => {
    if (event.key === "Escape") { list.hidden = true; search.setAttribute("aria-expanded", "false"); }
    if (event.key === "ArrowDown" && !list.hidden) { const first = options.find(option => !option.hidden); if (first) { event.preventDefault(); first.focus(); } }
  });
  list.addEventListener("keydown", event => { if (event.key === "Escape") { list.hidden = true; search.focus(); } });
});
swapDialog?.querySelector("form")?.addEventListener("submit", event => {
  const pickers = [...swapDialog.querySelectorAll("[data-swap-picker]")];
  for (const picker of pickers) {
    const search = picker.querySelector("[data-swap-search]");
    if (!picker.querySelector("[data-swap-id]").value) {
      event.preventDefault();
      search.setCustomValidity("Pilih SPV dari hasil pencarian.");
      search.reportValidity();
      return;
    }
  }
  if (pickers[0].querySelector("[data-swap-id]").value === pickers[1].querySelector("[data-swap-id]").value) {
    event.preventDefault();
    const search = pickers[1].querySelector("[data-swap-search]");
    search.setCustomValidity("Pilih dua SPV yang berbeda.");
    search.reportValidity();
  }
});
