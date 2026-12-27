const PAGE = 10;
let lastId = 0;

async function loadAllAccounts(reset) {
  if (reset) {
    lastId = 0;
    $("all-accounts").replaceChildren();
    $("more").hidden = true;
  }
  if (!session?.banker) return;

  $("more").disabled = true;
  try {
    const list = await api("GET", `/bank/banker/accounts?after_id=${lastId}&limit=${PAGE}`, null, session.token);
    for (const account of list) {
      const row = document.createElement("p");
      row.textContent = `#${account.id} · ${account.owner} · ${formatMoney(account.balance, account.currency)}`;
      $("all-accounts").append(row);
      lastId = account.id;
    }
    $("more").hidden = list.length < PAGE;
  } catch (error) {
    show(error.message, false);
  } finally {
    $("more").disabled = false;
  }
}

onSubmit("adjust", async (data, form) => {
  const amount = Math.round(Number(data.amount) * 100);
  await api("POST", `/bank/banker/accounts/${Number(data.account_id)}/${data.action}`, { amount }, session.token);
  form.reset();
  await loadAllAccounts(true);
  show("Balance updated.");
});

$("more").addEventListener("click", () => loadAllAccounts(false));
$("banker-logout").addEventListener("click", () => save(null));
document.addEventListener("session", () => loadAllAccounts(true));
loadAllAccounts(true);