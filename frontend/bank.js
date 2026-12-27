let accounts = [];

async function loadAccounts() {
  const list = $("accounts");
  const select = $("transfer").from_account_id;
  list.replaceChildren();
  select.replaceChildren();
  accounts = [];
  if (!session) return;

  try {
    accounts = (await api("GET", "/bank/accounts?page_id=1&page_size=10", null, session.token)) || [];
  } catch (err) {
    show(err.message, false);
    return;
  }

  for (const a of accounts) {
    const text = `#${a.id}: ${a.balance} ${a.currency}`;
    const item = document.createElement("li");
    item.textContent = text;
    list.append(item);
    select.add(new Option(text, a.id));
  }
}

onSubmit("account", async (data) => {
  await api("POST", "/bank/accounts",
    { owner: session.user.username, currency: data.currency }, session.token);
  await loadAccounts();
  show("Account opened.", true);
});

onSubmit("transfer", async (data, form) => {
  const from = accounts.find((a) => a.id === Number(data.from_account_id));
  if (!from) throw new Error("Open an account first.");

  await api("POST", "/bank/transfers", {
    from_account_id: from.id,
    to_account_id: Number(data.to_account_id),
    amount: Number(data.amount),
    currency: from.currency,
  }, session.token);

  form.reset();
  await loadAccounts();
  show("Money sent.", true);
});

document.addEventListener("session", loadAccounts);
loadAccounts();