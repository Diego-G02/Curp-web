const form = document.getElementById("curpForm");
const out = document.getElementById("curpOut");
const msg = document.getElementById("msg");
const copyBtn = document.getElementById("copyBtn");

form.addEventListener("submit", async (e) => {
  e.preventDefault(); // <-- CLAVE: evita que se vaya a ?nombres=...
  msg.textContent = "Generando…";
  out.textContent = "—";
  copyBtn.disabled = true;

  const fd = new FormData(form);
  const payload = Object.fromEntries(fd.entries());

  try {
    const res = await fetch("/api/curp", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(payload),
    });

    const data = await res.json();
    if (!res.ok) throw new Error(data.error || "Error");
out.textContent = data.curp;

let tokensText = "";
for (const [key, value] of Object.entries(data.tokens)) {
  tokensText += key + ": " + value + " | ";
}

msg.textContent = tokensText;
    copyBtn.disabled = false;
  } catch (err) {
    msg.textContent = "Error: " + err.message;
  }
});

copyBtn.addEventListener("click", async () => {
  try {
    await navigator.clipboard.writeText(out.textContent);
    msg.textContent = "CURP copiada 📋";
  } catch {
    msg.textContent = "No se pudo copiar automáticamente.";
  }
});