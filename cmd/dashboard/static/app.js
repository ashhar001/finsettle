const state = {
  health: { lastHeight: 0, eventCount: 0 },
  events: [],
  payments: [],
  compliance: [],
  participants: [],
  balances: [],
  indexerOnline: false,
  settlementOnline: false,
  activeView: "overview",
};

const titles = {
  overview: ["Overview", "Live operational view for tokenized deposits, payments, compliance, and audit events."],
  participants: ["Participants", "Onboard permissioned banks and institutions for settlement access."],
  deposits: ["Deposits", "Issue tokenized deposit balances and monitor locked liquidity."],
  payments: ["Payments", "Create, approve, settle, and monitor payment records."],
  compliance: ["Compliance", "Manage KYC, risk, and frozen account state."],
  events: ["Audit Events", "Inspect indexed on-chain events for audit and reconciliation."],
};

document.addEventListener("DOMContentLoaded", () => {
  bindNavigation();
  bindForms();
  bindFilters();
  document.getElementById("refreshButton").addEventListener("click", refresh);
  refresh();
  setInterval(refresh, 5000);
});

function bindNavigation() {
  document.querySelectorAll(".nav-tab").forEach((button) => {
    button.addEventListener("click", () => {
      state.activeView = button.dataset.view;
      document.querySelectorAll(".nav-tab").forEach((tab) => tab.classList.toggle("active", tab === button));
      document.querySelectorAll(".view").forEach((view) => view.classList.toggle("active", view.id === state.activeView));
      document.getElementById("viewTitle").textContent = titles[state.activeView][0];
      document.getElementById("viewSubtitle").textContent = titles[state.activeView][1];
    });
  });
}

function bindForms() {
  document.getElementById("participantForm").addEventListener("submit", async (event) => {
    event.preventDefault();
    const data = formData(event.currentTarget);
    const now = unixNow();
    await submitJSON("/api/settlement/participants", {
      participantId: data.participantId,
      legalName: data.legalName,
      address: data.address,
      role: data.role,
      status: data.status,
      allowedCurrencies: data.allowedCurrencies,
      jurisdiction: data.jurisdiction,
      createdAt: now,
      updatedAt: now,
    }, { user: "platform-operator@finsettle", role: "OPERATOR" });
  });

  document.getElementById("complianceForm").addEventListener("submit", async (event) => {
    event.preventDefault();
    const data = formData(event.currentTarget);
    await submitJSON("/api/settlement/compliance/accounts", {
      address: data.address,
      kycStatus: data.kycStatus,
      riskTier: data.riskTier,
      isFrozen: data.isFrozen === "true",
      updatedAt: unixNow(),
    }, { user: "compliance-officer@finsettle", role: "COMPLIANCE_OFFICER" });
  });

  document.getElementById("createPaymentForm").addEventListener("submit", async (event) => {
    event.preventDefault();
    const data = formData(event.currentTarget);
    await submitJSON("/api/settlement/payments", {
      paymentId: data.paymentId,
      sender: data.sender,
      receiver: data.receiver,
      amount: Number(data.amount),
      currency: data.currency,
      metadataHash: data.metadataHash,
      createdAt: unixNow(),
      instructionId: data.instructionId,
      endToEndId: data.endToEndId,
      clientReferenceId: data.clientReferenceId,
      idempotencyKey: data.idempotencyKey,
      debtorAgent: data.debtorAgent,
      creditorAgent: data.creditorAgent,
      settlementRail: data.settlementRail,
    }, { user: "payment-maker@finsettle", role: "SETTLEMENT_MAKER" });
  });

  document.getElementById("depositForm").addEventListener("submit", async (event) => {
    event.preventDefault();
    const data = formData(event.currentTarget);
    await submitJSON("/api/settlement/deposits/issue", {
      owner: data.owner,
      currency: data.currency,
      amount: Number(data.amount),
      updatedAt: unixNow(),
    }, { user: "treasury-operator@finsettle", role: "TREASURY" });
  });

  document.querySelectorAll("#updatePaymentForm button").forEach((button) => {
    button.addEventListener("click", () => {
      document.getElementById("updatePaymentForm").dataset.action = button.dataset.action;
    });
  });

  document.getElementById("updatePaymentForm").addEventListener("submit", async (event) => {
    event.preventDefault();
    const form = event.currentTarget;
    const data = formData(form);
    const action = form.dataset.action || "approve";
    const settledAt = action === "settle" ? Number(data.settledAt || unixNow()) : 0;
    await submitJSON(`/api/settlement/payments/${encodeURIComponent(data.paymentId)}/${action}`, {
      sender: data.sender,
      receiver: data.receiver,
      amount: Number(data.amount),
      currency: data.currency,
      metadataHash: data.metadataHash || "invoice-hash",
      createdAt: unixNow(),
      settledAt,
      instructionId: data.instructionId,
      endToEndId: data.endToEndId,
      clientReferenceId: data.clientReferenceId,
      idempotencyKey: data.idempotencyKey,
      debtorAgent: data.debtorAgent,
      creditorAgent: data.creditorAgent,
      settlementRail: data.settlementRail,
    }, action === "settle"
      ? { user: "treasury-settler@finsettle", role: "TREASURY" }
      : { user: "payment-checker@finsettle", role: "SETTLEMENT_CHECKER" });
  });
}

function bindFilters() {
  ["paymentSearch", "eventTypeFilter", "eventPaymentFilter"].forEach((id) => {
    document.getElementById(id).addEventListener("input", render);
  });
}

async function refresh() {
  await loadDashboardHealth();
  if (state.indexerOnline) {
    await loadEvents();
  } else {
    state.events = [];
  }
  deriveState();
  render();
  document.getElementById("lastRefresh").textContent = new Date().toLocaleTimeString();
}

async function loadDashboardHealth() {
  try {
    const health = await fetchJSON("/api/dashboard/health");
    state.indexerOnline = Boolean(health.indexer?.online);
    state.settlementOnline = Boolean(health.settlement?.online);
    setStatus("indexerStatus", state.indexerOnline ? "Online" : "Offline", state.indexerOnline ? "ok" : "error");
    setStatus("settlementStatus", state.settlementOnline ? "Online" : "Offline", state.settlementOnline ? "ok" : "error");

    if (state.indexerOnline) {
      const indexerHealth = await fetchJSON("/api/indexer/healthz");
      state.health = indexerHealth;
    } else {
      state.health = { lastHeight: 0, eventCount: 0 };
    }
  } catch (error) {
    state.indexerOnline = false;
    state.settlementOnline = false;
    setStatus("indexerStatus", "Offline", "error");
    setStatus("settlementStatus", "Offline", "error");
    state.health = { lastHeight: 0, eventCount: 0 };
  }
}

async function loadEvents() {
  try {
    const response = await fetchJSON("/api/indexer/events?limit=500");
    state.events = Array.isArray(response.events) ? response.events : [];
  } catch (error) {
    state.events = [];
  }
}

function deriveState() {
  const payments = new Map();
  const compliance = new Map();
  const participants = new Map();
  const balances = new Map();

  state.events
    .slice()
    .sort((a, b) => a.height - b.height || a.txIndex - b.txIndex)
    .forEach((event) => {
      const attrs = event.attributes || {};
      if (event.paymentId) {
        const current = payments.get(event.paymentId) || { paymentId: event.paymentId };
        payments.set(event.paymentId, {
          ...current,
          paymentId: event.paymentId,
          status: attrs.status || current.status || "UNKNOWN",
          amount: attrs.amount || current.amount || "",
          currency: attrs.currency || current.currency || "",
          sender: attrs.sender || current.sender || "",
          receiver: attrs.receiver || current.receiver || "",
          createdBy: attrs.created_by || current.createdBy || "",
          approvedBy: attrs.approved_by || current.approvedBy || "",
          settledBy: attrs.settled_by || current.settledBy || "",
          height: event.height,
          eventType: event.type,
        });
      }
      if (event.address) {
        const current = compliance.get(event.address) || { address: event.address };
        if (event.type.startsWith("compliance_")) {
          compliance.set(event.address, {
            ...current,
            address: event.address,
            kycStatus: attrs.kyc_status || current.kycStatus || "",
            riskTier: attrs.risk_tier || current.riskTier || "",
            isFrozen: attrs.is_frozen || current.isFrozen || "false",
            height: event.height,
          });
        }
      }
      if (event.participantId || event.type.startsWith("participant_")) {
        const id = event.participantId || attrs.participant_id || event.id;
        const current = participants.get(id) || { participantId: id };
        participants.set(id, {
          ...current,
          participantId: id,
          legalName: attrs.legal_name || current.legalName || "",
          address: attrs.address || current.address || "",
          role: attrs.role || current.role || "",
          status: attrs.status || current.status || "",
          allowedCurrencies: attrs.allowed_currencies || current.allowedCurrencies || "",
          jurisdiction: attrs.jurisdiction || current.jurisdiction || "",
          height: event.height,
        });
      }
      if (event.balanceId || event.type.startsWith("deposit_")) {
        const id = event.balanceId || attrs.balance_id || event.id;
        const current = balances.get(id) || { balanceId: id };
        balances.set(id, {
          ...current,
          balanceId: id,
          owner: attrs.owner || current.owner || "",
          currency: attrs.currency || current.currency || "",
          available: attrs.available || current.available || "0",
          locked: attrs.locked || current.locked || "0",
          height: event.height,
          lastEvent: event.type,
        });
      }
    });

  state.payments = Array.from(payments.values()).sort((a, b) => b.height - a.height);
  state.compliance = Array.from(compliance.values()).sort((a, b) => b.height - a.height);
  state.participants = Array.from(participants.values()).sort((a, b) => b.height - a.height);
  state.balances = Array.from(balances.values()).sort((a, b) => b.height - a.height);
}

function render() {
  renderMetrics();
  renderStatusBars();
  renderRecentActivity();
  renderParticipants();
  renderBalances();
  renderPayments();
  renderCompliance();
  renderEvents();
}

function renderMetrics() {
  document.getElementById("metricHeight").textContent = state.health.lastHeight || 0;
  document.getElementById("metricEvents").textContent = state.health.eventCount || state.events.length;
  document.getElementById("metricPayments").textContent = state.payments.length;
  document.getElementById("metricSettled").textContent = state.payments.filter((payment) => payment.status === "SETTLED").length;
  document.getElementById("metricParticipants").textContent = state.participants.length;
  document.getElementById("metricLocked").textContent = state.balances.reduce((sum, balance) => sum + Number(balance.locked || 0), 0);
}

function renderStatusBars() {
  const statuses = ["CREATED", "APPROVED", "SETTLED", "CANCELLED", "REJECTED"];
  const counts = Object.fromEntries(statuses.map((status) => [status, 0]));
  state.payments.forEach((payment) => {
    counts[payment.status] = (counts[payment.status] || 0) + 1;
  });
  const max = Math.max(...Object.values(counts), 1);
  const html = statuses
    .map((status) => {
      const count = counts[status] || 0;
      const width = Math.max((count / max) * 100, count > 0 ? 8 : 0);
      return `
        <div class="status-row">
          <header><span>${escapeHTML(status)}</span><strong>${count}</strong></header>
          <div class="bar"><div class="bar-fill" style="width:${width}%"></div></div>
        </div>
      `;
    })
    .join("");
  document.getElementById("statusBars").innerHTML = html || empty("No payment status data yet.");
}

function renderRecentActivity() {
  const items = state.events.slice(0, 8).map((event) => {
    const summary = eventSummary(event);
    return `
      <div class="activity-item">
        <strong>${escapeHTML(summary.title)}</strong>
        <span>${escapeHTML(summary.meta)} · height ${event.height} · tx ${event.txIndex}</span>
      </div>
    `;
  });
  document.getElementById("recentActivity").innerHTML = items.join("") || empty("No indexed activity yet.");
}

function renderPayments() {
  const query = document.getElementById("paymentSearch").value.trim().toLowerCase();
  const rows = state.payments
    .filter((payment) => !query || payment.paymentId.toLowerCase().includes(query))
    .map((payment) => `
      <tr>
        <td>${escapeHTML(payment.paymentId)}</td>
        <td>${statusPill(payment.status)}</td>
        <td>${escapeHTML(payment.amount)} ${escapeHTML(payment.currency)}</td>
        <td>${shortAddress(payment.sender)}</td>
        <td>${shortAddress(payment.receiver)}</td>
        <td>${payment.height || ""}</td>
      </tr>
    `);
  document.getElementById("paymentsTable").innerHTML = rows.join("") || tableEmpty(6, "No payments indexed yet.");
}

function renderParticipants() {
  const rows = state.participants.map((participant) => `
    <tr>
      <td>${escapeHTML(participant.participantId)}</td>
      <td>${escapeHTML(participant.legalName)}</td>
      <td>${shortAddress(participant.address)}</td>
      <td>${escapeHTML(participant.role)}</td>
      <td>${statusPill(participant.status)}</td>
      <td>${escapeHTML(participant.allowedCurrencies)}</td>
      <td>${participant.height || ""}</td>
    </tr>
  `);
  document.getElementById("participantsTable").innerHTML = rows.join("") || tableEmpty(7, "No participants indexed yet.");
}

function renderBalances() {
  const rows = state.balances.map((balance) => `
    <tr>
      <td>${shortAddress(balance.owner)}</td>
      <td>${escapeHTML(balance.currency)}</td>
      <td>${escapeHTML(balance.available)}</td>
      <td>${escapeHTML(balance.locked)}</td>
      <td>${escapeHTML(balance.lastEvent || "")}</td>
      <td>${balance.height || ""}</td>
    </tr>
  `);
  document.getElementById("balancesTable").innerHTML = rows.join("") || tableEmpty(6, "No tokenized deposit balances indexed yet.");
}

function renderCompliance() {
  const rows = state.compliance.map((account) => `
    <tr>
      <td>${escapeHTML(account.address)}</td>
      <td>${escapeHTML(account.kycStatus)}</td>
      <td>${escapeHTML(account.riskTier)}</td>
      <td>${escapeHTML(account.isFrozen)}</td>
      <td>${account.height || ""}</td>
    </tr>
  `);
  document.getElementById("complianceTable").innerHTML = rows.join("") || tableEmpty(5, "No compliance accounts indexed yet.");
}

function renderEvents() {
  const type = document.getElementById("eventTypeFilter").value;
  const paymentID = document.getElementById("eventPaymentFilter").value.trim().toLowerCase();
  const items = state.events
    .filter((event) => !type || event.type === type)
    .filter((event) => !paymentID || (event.paymentId || "").toLowerCase().includes(paymentID))
    .slice(0, 100)
    .map((event) => {
      const summary = eventSummary(event);
      return `
        <div class="event-item">
          <div class="event-topline">
            <div>
              <strong>${escapeHTML(summary.title)}</strong>
              <span>${escapeHTML(summary.meta)} · height ${event.height} · tx ${event.txIndex}</span>
            </div>
            ${summary.status ? statusPill(summary.status) : ""}
          </div>
          <div class="event-tags">${summary.tags.map((tag) => `<span>${escapeHTML(tag)}</span>`).join("")}</div>
          <details>
            <summary>Raw event attributes</summary>
            <pre>${escapeHTML(JSON.stringify(event.attributes || {}, null, 2))}</pre>
          </details>
        </div>
      `;
    });
  document.getElementById("eventsList").innerHTML = items.join("") || empty("No audit events match the current filter.");
}

function eventSummary(event) {
  const attrs = event.attributes || {};
  const tags = [];
  let title = event.type;
  let meta = event.paymentId || event.address || event.id;
  let status = attrs.status || "";

  if (event.type === "payment_created") {
    title = "Payment created";
    tags.push(`${attrs.amount || ""} ${attrs.currency || ""}`.trim());
    tags.push(`status ${attrs.status || "CREATED"}`);
    if (attrs.created_by) tags.push(`maker ${attrs.created_by}`);
  }

  if (event.type === "payment_updated") {
    const previous = attrs.previous_status || "UNKNOWN";
    const next = attrs.status || "UNKNOWN";
    title = next === "SETTLED" ? "Payment settled" : `Payment moved to ${next.toLowerCase()}`;
    meta = `${event.paymentId || attrs.payment_id || event.id} · ${previous} to ${next}`;
    tags.push(`${attrs.amount || ""} ${attrs.currency || ""}`.trim());
    tags.push(`previous ${previous}`);
    tags.push(`current ${next}`);
    if (attrs.approved_by) tags.push(`checker ${attrs.approved_by}`);
    if (attrs.settled_by) tags.push(`settler ${attrs.settled_by}`);
    if (attrs.settled_at && attrs.settled_at !== "0") {
      tags.push(`settled_at ${attrs.settled_at}`);
    }
  }

  if (event.type === "payment_deleted") {
    title = "Payment deleted";
    tags.push(`last status ${attrs.status || "UNKNOWN"}`);
  }

  if (event.type === "compliance_account_created") {
    title = "Compliance account created";
    tags.push(`KYC ${attrs.kyc_status || "UNKNOWN"}`);
    tags.push(`risk ${attrs.risk_tier || "UNKNOWN"}`);
    tags.push(`frozen ${attrs.is_frozen || "false"}`);
    status = attrs.kyc_status || "";
  }

  if (event.type === "compliance_account_updated") {
    title = "Compliance account updated";
    tags.push(`KYC ${attrs.kyc_status || "UNKNOWN"}`);
    tags.push(`risk ${attrs.risk_tier || "UNKNOWN"}`);
    tags.push(`frozen ${attrs.is_frozen || "false"}`);
    status = attrs.kyc_status || "";
  }

  if (event.type.startsWith("participant_")) {
    title = event.type === "participant_registered" ? "Participant registered" : "Participant updated";
    if (event.type === "participant_suspended") title = "Participant suspended";
    meta = attrs.participant_id || event.id;
    tags.push(attrs.legal_name || "");
    tags.push(`role ${attrs.role || "UNKNOWN"}`);
    tags.push(`status ${attrs.status || "UNKNOWN"}`);
    tags.push(`currencies ${attrs.allowed_currencies || ""}`);
    status = attrs.status || "";
  }

  if (event.type.startsWith("deposit_")) {
    const labels = {
      deposit_issued: "Deposit issued",
      deposit_redeemed: "Deposit redeemed",
      deposit_locked: "Funds locked",
      deposit_released: "Funds released",
      deposit_settled: "Deposit settled",
      deposit_deleted: "Deposit deleted",
    };
    title = labels[event.type] || event.type;
    meta = attrs.balance_id || attrs.owner || event.id;
    tags.push(`${attrs.amount || ""} ${attrs.currency || ""}`.trim());
    tags.push(`available ${attrs.available || "0"}`);
    tags.push(`locked ${attrs.locked || "0"}`);
    if (attrs.payment_id) tags.push(`payment ${attrs.payment_id}`);
  }

  return {
    title,
    meta,
    status,
    tags: tags.filter(Boolean),
  };
}

async function submitJSON(path, payload, principal = { user: "demo-user@finsettle", role: "OPERATOR" }) {
  try {
    const response = await fetch(path, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        "X-FinSettle-User": principal.user,
        "X-FinSettle-Role": principal.role,
      },
      body: JSON.stringify(payload),
    });
    const body = await response.json().catch(() => ({}));
    if (!response.ok) {
      throw new Error(body.error || `Request failed with ${response.status}`);
    }
    toast(body.txHash ? `Submitted tx ${body.txHash}` : "Request submitted");
    setTimeout(refresh, 1200);
  } catch (error) {
    toast(error.message);
  }
}

async function fetchJSON(path) {
  const response = await fetch(path);
  if (!response.ok) {
    throw new Error(`GET ${path} failed with ${response.status}`);
  }
  return response.json();
}

function formData(form) {
  return Object.fromEntries(new FormData(form).entries());
}

function setStatus(id, text, kind) {
  const node = document.getElementById(id);
  node.textContent = text;
  node.className = kind === "ok" ? "status-pill status-ok" : "status-pill status-error";
}

function statusPill(status) {
  const className = `status-pill status-${String(status || "unknown").toLowerCase()}`;
  return `<span class="${className}">${escapeHTML(status || "UNKNOWN")}</span>`;
}

function shortAddress(value) {
  if (!value) return "";
  if (value.length <= 18) return escapeHTML(value);
  return `${escapeHTML(value.slice(0, 10))}...${escapeHTML(value.slice(-8))}`;
}

function empty(text) {
  return `<div class="empty-state">${escapeHTML(text)}</div>`;
}

function tableEmpty(colspan, text) {
  return `<tr><td colspan="${colspan}" class="empty-state">${escapeHTML(text)}</td></tr>`;
}

function toast(message) {
  const node = document.getElementById("toast");
  node.textContent = message;
  node.classList.add("active");
  clearTimeout(node.timeout);
  node.timeout = setTimeout(() => node.classList.remove("active"), 3500);
}

function unixNow() {
  return Math.floor(Date.now() / 1000);
}

function escapeHTML(value) {
  return String(value ?? "")
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;")
    .replaceAll("'", "&#039;");
}
