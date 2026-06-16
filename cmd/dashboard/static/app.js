const state = {
  health: { lastHeight: 0, eventCount: 0 },
  events: [],
  payments: [],
  compliance: [],
  participants: [],
  balances: [],
  blocks: [],
  reconciliation: emptyReconciliation(),
  indexerOnline: false,
  settlementOnline: false,
  activeView: "overview",
  selectedPaymentId: "",
};

const titles = {
  overview: ["Overview", "Live operational view for tokenized deposits, payments, compliance, and audit events."],
  participants: ["Participants", "Onboard permissioned banks and institutions for settlement access."],
  deposits: ["Deposits", "Issue tokenized deposit balances and monitor locked liquidity."],
  payments: ["Payments", "Create, approve, settle, and monitor payment records."],
  reconciliation: ["Reconciliation", "Liquidity, balance movement, settlement finality, and exportable audit evidence."],
  compliance: ["Compliance", "Manage KYC, risk, and frozen account state."],
  events: ["Audit Events", "Inspect indexed on-chain events for audit and reconciliation."],
};

document.addEventListener("DOMContentLoaded", () => {
  bindNavigation();
  bindForms();
  bindFilters();
  bindPaymentDrawer();
  bindReconciliationExports();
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

function bindPaymentDrawer() {
  document.getElementById("paymentsTable").addEventListener("click", (event) => {
    const button = event.target.closest("[data-payment-id]");
    if (!button) return;
    openPaymentDrawer(button.dataset.paymentId);
  });
  document.getElementById("closePaymentDrawer").addEventListener("click", closePaymentDrawer);
  document.getElementById("drawerBackdrop").addEventListener("click", closePaymentDrawer);
  document.addEventListener("keydown", (event) => {
    if (event.key === "Escape") closePaymentDrawer();
  });
}

function bindReconciliationExports() {
  document.getElementById("exportReconciliationJSON").addEventListener("click", () => {
    const payload = {
      generatedAt: new Date().toISOString(),
      indexedHeight: state.health.lastHeight || 0,
      reconciliation: state.reconciliation,
    };
    downloadFile("finsettle-reconciliation.json", "application/json", JSON.stringify(payload, null, 2));
  });
  document.getElementById("exportReconciliationCSV").addEventListener("click", () => {
    downloadFile("finsettle-reconciliation.csv", "text/csv", reconciliationCSV());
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
  const blockEventCounts = new Map();

  state.events
    .slice()
    .sort((a, b) => a.height - b.height || a.txIndex - b.txIndex)
    .forEach((event) => {
      const attrs = event.attributes || {};
      blockEventCounts.set(event.height, (blockEventCounts.get(event.height) || 0) + 1);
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
  state.blocks = deriveRecentBlocks(state.health.lastHeight || 0, blockEventCounts);
  state.reconciliation = deriveReconciliation(state.events, state.balances, state.payments);
}

function render() {
  renderMetrics();
  renderStatusBars();
  renderLiveBlocks();
  renderRecentActivity();
  renderParticipants();
  renderBalances();
  renderPayments();
  renderReconciliation();
  renderCompliance();
  renderEvents();
  if (state.selectedPaymentId) renderPaymentDrawer();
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

function renderLiveBlocks() {
  document.getElementById("blockHead").textContent = `Height ${state.health.lastHeight || 0}`;
  const rows = state.blocks.map((block) => `
    <div class="block-row">
      <div>
        <strong>#${block.height}</strong>
        <span>${block.eventCount} indexed event${block.eventCount === 1 ? "" : "s"}</span>
      </div>
      <span class="block-dot ${block.eventCount > 0 ? "active" : ""}" title="${block.eventCount > 0 ? "Business event indexed" : "Block indexed"}"></span>
    </div>
  `);
  document.getElementById("liveBlocks").innerHTML = rows.join("") || empty("Waiting for indexed blocks.");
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
        <td><button class="table-action" type="button" data-payment-id="${escapeAttribute(payment.paymentId)}">Inspect</button></td>
        <td>${payment.height || ""}</td>
      </tr>
    `);
  document.getElementById("paymentsTable").innerHTML = rows.join("") || tableEmpty(7, "No payments indexed yet.");
}

function renderReconciliation() {
  const recon = state.reconciliation;
  document.getElementById("reconIssued").textContent = formatAmount(recon.totals.issued);
  document.getElementById("reconAvailable").textContent = formatAmount(recon.totals.available);
  document.getElementById("reconLocked").textContent = formatAmount(recon.totals.locked);
  document.getElementById("reconSettled").textContent = formatAmount(recon.totals.settled);
  document.getElementById("reconAsOf").textContent = `As of height ${state.health.lastHeight || 0}`;

  const currencyRows = recon.currencyLiquidity.map((item) => `
    <div class="liquidity-row">
      <div>
        <strong>${escapeHTML(item.currency)}</strong>
        <span>${formatAmount(item.available)} available · ${formatAmount(item.locked)} locked</span>
      </div>
      <span>${formatAmount(item.total)}</span>
    </div>
  `);
  document.getElementById("currencyLiquidity").innerHTML = currencyRows.join("") || empty("No liquidity indexed yet.");

  const balanceRows = recon.balances.map((row) => `
    <tr>
      <td>${shortAddress(row.owner)}</td>
      <td>${escapeHTML(row.currency)}</td>
      <td>${formatAmount(row.issued)}</td>
      <td>${formatAmount(row.lockedMovement)}</td>
      <td>${formatAmount(row.settledIn)}</td>
      <td>${formatAmount(row.settledOut)}</td>
      <td>${formatAmount(row.available)}</td>
      <td>${formatAmount(row.currentLocked)}</td>
      <td>${formatAmount(row.closing)}</td>
    </tr>
  `);
  document.getElementById("reconciliationTable").innerHTML = balanceRows.join("") || tableEmpty(9, "No balance movements indexed yet.");

  const finalityRows = recon.finality.map((row) => `
    <tr>
      <td>${escapeHTML(row.paymentId)}</td>
      <td>${statusPill(row.status)}</td>
      <td>${formatAmount(row.amount)} ${escapeHTML(row.currency)}</td>
      <td>${heightRef(row.createdHeight, row.createdTxIndex)}</td>
      <td>${heightRef(row.lockedHeight, row.lockedTxIndex)}</td>
      <td>${heightRef(row.approvedHeight, row.approvedTxIndex)}</td>
      <td>${heightRef(row.settledHeight, row.settledTxIndex)}</td>
      <td>${statusPill(row.finality)}</td>
    </tr>
  `);
  document.getElementById("finalityTable").innerHTML = finalityRows.join("") || tableEmpty(8, "No payment finality data indexed yet.");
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

function openPaymentDrawer(paymentId) {
  state.selectedPaymentId = paymentId;
  document.getElementById("drawerBackdrop").hidden = false;
  document.getElementById("paymentDrawer").hidden = false;
  renderPaymentDrawer();
}

function closePaymentDrawer() {
  state.selectedPaymentId = "";
  document.getElementById("drawerBackdrop").hidden = true;
  document.getElementById("paymentDrawer").hidden = true;
}

function renderPaymentDrawer() {
  const payment = state.payments.find((item) => item.paymentId === state.selectedPaymentId);
  const drawer = document.getElementById("paymentDrawer");
  if (!payment || drawer.hidden) return;

  const paymentEvents = state.events
    .filter((event) => event.paymentId === payment.paymentId || event.attributes?.payment_id === payment.paymentId)
    .slice()
    .sort((a, b) => a.height - b.height || a.txIndex - b.txIndex);

  document.getElementById("paymentDrawerTitle").textContent = payment.paymentId;
  document.getElementById("paymentDrawerBody").innerHTML = `
    <section class="drawer-section">
      <div class="detail-grid">
        ${detailItem("Status", statusPill(payment.status))}
        ${detailItem("Amount", `${escapeHTML(payment.amount)} ${escapeHTML(payment.currency)}`)}
        ${detailItem("Sender", shortAddress(payment.sender))}
        ${detailItem("Receiver", shortAddress(payment.receiver))}
        ${detailItem("Maker", payment.createdBy ? escapeHTML(payment.createdBy) : "Pending")}
        ${detailItem("Checker", payment.approvedBy ? escapeHTML(payment.approvedBy) : "Pending")}
        ${detailItem("Settler", payment.settledBy ? escapeHTML(payment.settledBy) : "Pending")}
        ${detailItem("Last Height", String(payment.height || ""))}
      </div>
    </section>
    <section class="drawer-section">
      <h4>Lifecycle</h4>
      <div class="timeline">
        ${renderPaymentTimeline(paymentEvents)}
      </div>
    </section>
    <section class="drawer-section">
      <h4>Control Evidence</h4>
      <div class="control-list">
        ${controlEvidence(payment)}
      </div>
    </section>
  `;
}

function renderPaymentTimeline(events) {
  if (events.length === 0) return empty("No lifecycle events indexed for this payment yet.");
  return events.map((event) => {
    const summary = eventSummary(event);
    return `
      <div class="timeline-item">
        <div class="timeline-marker"></div>
        <div>
          <strong>${escapeHTML(summary.title)}</strong>
          <span>${escapeHTML(summary.meta)} · height ${event.height} · tx ${event.txIndex}</span>
          <div class="event-tags">${summary.tags.map((tag) => `<span>${escapeHTML(tag)}</span>`).join("")}</div>
        </div>
      </div>
    `;
  }).join("");
}

function controlEvidence(payment) {
  const controls = [
    ["Instruction captured", Boolean(payment.paymentId)],
    ["Maker recorded", Boolean(payment.createdBy)],
    ["Checker separation", Boolean(payment.approvedBy && payment.approvedBy !== payment.createdBy)],
    ["Settlement actor recorded", Boolean(payment.settledBy && payment.settledBy !== payment.createdBy)],
    ["Final settlement", payment.status === "SETTLED"],
  ];
  return controls.map(([label, passed]) => `
    <div class="control-row">
      <span class="control-dot ${passed ? "passed" : ""}"></span>
      <span>${escapeHTML(label)}</span>
    </div>
  `).join("");
}

function detailItem(label, value) {
  return `
    <div class="detail-item">
      <span>${escapeHTML(label)}</span>
      <strong>${value}</strong>
    </div>
  `;
}

function deriveRecentBlocks(lastHeight, eventCounts) {
  if (!lastHeight) return [];
  const first = Math.max(1, lastHeight - 7);
  const blocks = [];
  for (let height = lastHeight; height >= first; height -= 1) {
    blocks.push({ height, eventCount: eventCounts.get(height) || 0 });
  }
  return blocks;
}

function deriveReconciliation(events, balances, payments) {
  const paymentByID = new Map(payments.map((payment) => [payment.paymentId, payment]));
  const balanceMap = new Map();
  const currencyMap = new Map();
  const finalityMap = new Map(payments.map((payment) => [payment.paymentId, {
    paymentId: payment.paymentId,
    status: payment.status || "UNKNOWN",
    amount: amountNumber(payment.amount),
    currency: payment.currency || "",
    createdHeight: 0,
    createdTxIndex: 0,
    lockedHeight: 0,
    lockedTxIndex: 0,
    approvedHeight: 0,
    approvedTxIndex: 0,
    settledHeight: 0,
    settledTxIndex: 0,
    finality: payment.status === "SETTLED" ? "COMMITTED" : "PENDING",
  }]));

  balances.forEach((balance) => {
    const key = balance.balanceId || balanceKey(balance.owner, balance.currency);
    const row = ensureBalanceRow(balanceMap, key, balance.owner, balance.currency);
    row.available = amountNumber(balance.available);
    row.currentLocked = amountNumber(balance.locked);
    row.closing = row.available + row.currentLocked;
    row.lastHeight = Math.max(row.lastHeight, Number(balance.height || 0));
  });

  events
    .slice()
    .sort((a, b) => a.height - b.height || a.txIndex - b.txIndex)
    .forEach((event) => {
      const attrs = event.attributes || {};
      if (event.type.startsWith("deposit_")) {
        const key = attrs.balance_id || event.balanceId || balanceKey(attrs.owner, attrs.currency);
        const row = ensureBalanceRow(balanceMap, key, attrs.owner, attrs.currency);
        const amount = amountNumber(attrs.amount);
        row.lastHeight = Math.max(row.lastHeight, Number(event.height || 0));

        if (event.type === "deposit_issued") row.issued += amount;
        if (event.type === "deposit_redeemed") row.redeemed += amount;
        if (event.type === "deposit_locked") row.lockedMovement += amount;
        if (event.type === "deposit_released") row.released += amount;
        if (event.type === "deposit_settled") {
          const payment = paymentByID.get(attrs.payment_id);
          if (payment && attrs.owner === payment.receiver) row.settledIn += amount;
          if (payment && attrs.owner === payment.sender) row.settledOut += amount;
        }
      }

      if (event.paymentId || attrs.payment_id) {
        const paymentId = event.paymentId || attrs.payment_id;
        const current = finalityMap.get(paymentId) || {
          paymentId,
          status: attrs.status || "UNKNOWN",
          amount: amountNumber(attrs.amount),
          currency: attrs.currency || "",
          createdHeight: 0,
          createdTxIndex: 0,
          lockedHeight: 0,
          lockedTxIndex: 0,
          approvedHeight: 0,
          approvedTxIndex: 0,
          settledHeight: 0,
          settledTxIndex: 0,
          finality: "PENDING",
        };
        if (attrs.amount) current.amount = amountNumber(attrs.amount);
        if (attrs.currency) current.currency = attrs.currency;
        if (attrs.status) current.status = attrs.status;
        if (event.type === "payment_created") {
          current.createdHeight = event.height;
          current.createdTxIndex = event.txIndex;
        }
        if (event.type === "deposit_locked") {
          current.lockedHeight = event.height;
          current.lockedTxIndex = event.txIndex;
        }
        if (event.type === "payment_updated" && attrs.status === "APPROVED") {
          current.approvedHeight = event.height;
          current.approvedTxIndex = event.txIndex;
        }
        if (event.type === "payment_updated" && attrs.status === "SETTLED") {
          current.settledHeight = event.height;
          current.settledTxIndex = event.txIndex;
          current.finality = "COMMITTED";
        }
        finalityMap.set(paymentId, current);
      }
    });

  const balanceRows = Array.from(balanceMap.values()).map((row) => ({
    ...row,
    closing: row.available + row.currentLocked,
  })).sort((a, b) => b.lastHeight - a.lastHeight);

  balances.forEach((balance) => {
    const currency = balance.currency || "UNKNOWN";
    const current = currencyMap.get(currency) || { currency, available: 0, locked: 0, total: 0 };
    current.available += amountNumber(balance.available);
    current.locked += amountNumber(balance.locked);
    current.total = current.available + current.locked;
    currencyMap.set(currency, current);
  });

  const settledPaymentIDs = new Set();
  const totals = {
    issued: 0,
    redeemed: 0,
    available: balanceRows.reduce((sum, row) => sum + row.available, 0),
    locked: balanceRows.reduce((sum, row) => sum + row.currentLocked, 0),
    settled: 0,
  };
  balanceRows.forEach((row) => {
    totals.issued += row.issued;
    totals.redeemed += row.redeemed;
  });
  Array.from(finalityMap.values()).forEach((row) => {
    if (row.finality === "COMMITTED" && !settledPaymentIDs.has(row.paymentId)) {
      totals.settled += row.amount;
      settledPaymentIDs.add(row.paymentId);
    }
  });

  return {
    totals,
    currencyLiquidity: Array.from(currencyMap.values()).sort((a, b) => a.currency.localeCompare(b.currency)),
    balances: balanceRows,
    finality: Array.from(finalityMap.values()).sort((a, b) => {
      const aHeight = Math.max(a.settledHeight, a.approvedHeight, a.createdHeight);
      const bHeight = Math.max(b.settledHeight, b.approvedHeight, b.createdHeight);
      return bHeight - aHeight;
    }),
  };
}

function ensureBalanceRow(balanceMap, key, owner, currency) {
  const id = key || balanceKey(owner, currency);
  if (!balanceMap.has(id)) {
    balanceMap.set(id, {
      balanceId: id,
      owner: owner || "",
      currency: currency || "",
      issued: 0,
      redeemed: 0,
      lockedMovement: 0,
      released: 0,
      settledIn: 0,
      settledOut: 0,
      available: 0,
      currentLocked: 0,
      closing: 0,
      lastHeight: 0,
    });
  }
  const row = balanceMap.get(id);
  if (!row.owner && owner) row.owner = owner;
  if (!row.currency && currency) row.currency = currency;
  return row;
}

function emptyReconciliation() {
  return {
    totals: { issued: 0, redeemed: 0, available: 0, locked: 0, settled: 0 },
    currencyLiquidity: [],
    balances: [],
    finality: [],
  };
}

function reconciliationCSV() {
  const headers = ["owner", "currency", "issued", "redeemed", "locked_movement", "released", "settled_in", "settled_out", "available", "current_locked", "closing", "last_height"];
  const rows = state.reconciliation.balances.map((row) => [
    row.owner,
    row.currency,
    row.issued,
    row.redeemed,
    row.lockedMovement,
    row.released,
    row.settledIn,
    row.settledOut,
    row.available,
    row.currentLocked,
    row.closing,
    row.lastHeight,
  ]);
  return [headers, ...rows].map((row) => row.map(csvCell).join(",")).join("\n");
}

function downloadFile(filename, type, content) {
  const blob = new Blob([content], { type });
  const url = URL.createObjectURL(blob);
  const link = document.createElement("a");
  link.href = url;
  link.download = filename;
  document.body.appendChild(link);
  link.click();
  link.remove();
  URL.revokeObjectURL(url);
}

function csvCell(value) {
  const text = String(value ?? "");
  return `"${text.replaceAll('"', '""')}"`;
}

function balanceKey(owner, currency) {
  return `${owner || ""}|${currency || ""}`;
}

function heightRef(height, txIndex) {
  if (!height) return "";
  return `#${height} / tx ${txIndex || 0}`;
}

function amountNumber(value) {
  const parsed = Number(value || 0);
  return Number.isFinite(parsed) ? parsed : 0;
}

function formatAmount(value) {
  return new Intl.NumberFormat("en-US", { maximumFractionDigits: 0 }).format(amountNumber(value));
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

function escapeAttribute(value) {
  return escapeHTML(value);
}
