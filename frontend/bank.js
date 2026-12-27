
let accounts = [];

function formatMoney(amount, currency) {
  const value = Number(amount || 0) / 100;

  try {
    return new Intl.NumberFormat("en-US", {
      style: "currency",
      currency,
      minimumFractionDigits: 2,
      maximumFractionDigits: 2,
    }).format(value);
  } catch {
    return `${currency} ${value.toFixed(2)}`;
  }
}

function updateSummary() {
  $("account-count").textContent = accounts.length;

  const currencies = new Set(accounts.map((account) => account.currency));

  $("currency-count").textContent = currencies.size;
}

function renderAccounts() {
  const container = $("accounts");
  const select = $("transfer").elements.from_account_id;

  container.replaceChildren();

  select.replaceChildren(
    new Option("Select source account", "")
  );

  updateSummary();

  if (!accounts.length) {
    const empty = document.createElement("div");
    empty.className = "empty-state";
    empty.textContent =
      "No accounts yet. Open your first account to get started.";
    container.append(empty);
    return;
  }

  for (const account of accounts) {
    const card = document.createElement("article");
    card.className = "account-card";

    const label = document.createElement("div");
    label.className = "account-label";
    label.textContent = "SIMPLEBANK ACCOUNT";

    const id = document.createElement("div");
    id.className = "account-number";
    id.textContent = `ACCOUNT ID · ${account.id}`;

    const balance = document.createElement("div");
    balance.className = "account-balance";
    balance.textContent = formatMoney(
      account.balance,
      account.currency
    );

    const currency = document.createElement("div");
    currency.className = "account-currency";
    currency.textContent = account.currency;

    card.append(label, id, balance, currency);
    container.append(card);

    const option = new Option(
      `#${account.id} · ${account.currency} · ${formatMoney(account.balance, account.currency)}`,
      account.id
    );

    select.add(option);
  }
}

async function loadAccounts() {
  if (!session) {
    accounts = [];
    renderAccounts();
    return;
  }

  try {
    const result = await api(
      "GET",
      "/bank/accounts?page_id=1&page_size=10",
      null,
      session.token
    );

    accounts = Array.isArray(result) ? result : [];

    renderAccounts();
  } catch (error) {
    show(error.message, false);
  }
}

// Create account.
onSubmit("account", async (data) => {
  await api(
    "POST",
    "/bank/accounts",
    {
      owner: session.user.username,
      currency: data.currency,
    },
    session.token
  );

  await loadAccounts();

  show(
    "Your new " + data.currency + " account has been opened.",
    true
  );
});

// Transfer money.
onSubmit("transfer", async (data, form) => {
  const sourceId = Number(data.from_account_id);
  const destinationId = Number(data.to_account_id);

  const source = accounts.find(
    (account) => Number(account.id) === sourceId
  );

  if (!source) {
    throw new Error("Please select a valid source account.");
  }

  if (!Number.isSafeInteger(destinationId) || destinationId <= 0) {
    throw new Error("Enter a valid recipient account ID.");
  }

  const decimalAmount = Number(data.amount);

  if (!Number.isFinite(decimalAmount) || decimalAmount <= 0) {
    throw new Error("Enter a valid transfer amount.");
  }

  const amount = Math.round(decimalAmount * 100);

  if (!Number.isSafeInteger(amount) || amount <= 0) {
    throw new Error("Transfer amount is invalid.");
  }

  if (amount > source.balance) {
    throw new Error("Your source account may not have sufficient funds.");
  }

  await api(
    "POST",
    "/bank/transfers",
    {
      from_account_id: sourceId,
      to_account_id: destinationId,
      amount,
      currency: source.currency,
    },
    session.token
  );

  form.reset();

  await loadAccounts();

  show("Transfer completed successfully.", true);
});

// Reload accounts whenever authentication changes.
document.addEventListener("session", loadAccounts);

loadAccounts();
