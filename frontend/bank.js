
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
  const currencies = new Set(
    accounts.map((account) => account.currency)
  );

  $("account-count").textContent = accounts.length;
  $("currency-count").textContent = currencies.size;

  $("accounts-page-count").textContent = accounts.length;
  $("accounts-page-currencies").textContent = currencies.size;
}

function renderCurrencyTotals() {
  const container = $("currency-totals");
  container.replaceChildren();

  if (!accounts.length) {
    const empty = document.createElement("div");
    empty.className = "empty-state";
    empty.textContent = "Open an account to see your balance summary.";
    container.append(empty);
    return;
  }

  const totals = new Map();

  for (const account of accounts) {
    const currency = account.currency;
    const balance = Number(account.balance || 0);

    totals.set(
      currency,
      (totals.get(currency) || 0) + balance
    );
  }

  for (const [currency, balance] of totals) {
    const card = document.createElement("article");
    card.className = "currency-total-card";

    const label = document.createElement("span");
    label.textContent = currency;

    const amount = document.createElement("strong");
    amount.textContent = formatMoney(balance, currency);

    const description = document.createElement("small");
    description.textContent = "Combined account balance";

    card.append(label, amount, description);
    container.append(card);
  }
}

function createAccountCard(account) {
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

  return card;
}

function renderAccounts() {
  const container = $("accounts");
  const overviewContainer = $("overview-accounts");
  const select = $("transfer").elements.from_account_id;

  container.replaceChildren();
  overviewContainer.replaceChildren();

  select.replaceChildren(
    new Option("Select source account", "")
  );

  updateSummary();
  renderCurrencyTotals();

  if (!accounts.length) {
    const empty = document.createElement("div");
    empty.className = "empty-state";
    empty.textContent =
      "No accounts yet. Open your first account to get started.";

    container.append(empty);
    overviewContainer.append(empty.cloneNode(true));
    return;
  }

  for (const account of accounts) {
    container.append(createAccountCard(account));

    const option = new Option(
      `#${account.id} · ${account.currency} · ${formatMoney(
        account.balance,
        account.currency
      )}`,
      account.id
    );

    select.add(option);
  }

  // Show only the first three accounts on the overview page.
  accounts.slice(0, 3).forEach((account) => {
    overviewContainer.append(createAccountCard(account));
  });
}


async function loadAccounts() {
  if (!session) {
    accounts = [];
    renderAccounts();
    return;
  }

  try {
    const allAccounts = [];
    let pageId = 1;
    let page = [];

    do {
      page = await api(
        "GET",
        `/bank/accounts?page_id=${pageId}&page_size=10`,
        null,
        session.token
      );

      if (!Array.isArray(page)) {
        throw new Error("Unexpected accounts response from server.");
      }

      allAccounts.push(...page);
      pageId++;
    } while (page.length === 10);

    accounts = allAccounts;
    renderAccounts();

  } catch (error) {
    show(error.message, false);
  }
}


// Create bank account.
onSubmit("account", async (data, form) => {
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

  form.reset();

  showPage("overview");

  show(
    `Your new ${data.currency} account has been opened.`,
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

  if (sourceId === destinationId) {
    throw new Error("Source and destination accounts must be different.");
  }

  const decimalAmount = Number(data.amount);

  if (!Number.isFinite(decimalAmount) || decimalAmount <= 0) {
    throw new Error("Enter a valid transfer amount.");
  }

  const amount = Math.round(decimalAmount * 100);

  if (!Number.isSafeInteger(amount) || amount <= 0) {
    throw new Error("Transfer amount is invalid.");
  }

  if (amount > Number(source.balance)) {
    throw new Error("Insufficient funds in the selected account.");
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

  showPage("overview");

  show("Transfer completed successfully.", true);
});

// Refresh accounts after login/logout.
document.addEventListener("session", loadAccounts);

loadAccounts();
