document.addEventListener("submit", async e => {
	const form = e.target, msg = form.querySelector(".ux-msg"), btn = form.querySelector("[type=submit]");
	if (!msg) return;
	e.preventDefault();
	btn.disabled = true;
	try {
		let res = await fetch(form.action, { method: "POST", body: new URLSearchParams(new FormData(form)) });
		if (res.ok && form.dataset.passkey) res = await passkey(form, (await res.json()).publicKey);
		if (res.redirected) return location.replace(res.url); // "back" does not show the form again
		msg.innerHTML = await res.text();
	} catch (err) {
		console.warn(err);
		msg.textContent = form.dataset.passkey ? "The passkey was not used. Try again, or use another way." : "Could not reach the server. Try again.";
	} finally {
		btn.disabled = false;
	}
});
// Asks the browser for the passkey and sends it to the server.
async function passkey(form, options) {
	const key = form.dataset.passkey === "create"
		? await navigator.credentials.create({ publicKey: PublicKeyCredential.parseCreationOptionsFromJSON(options) })
		: await navigator.credentials.get({ publicKey: PublicKeyCredential.parseRequestOptionsFromJSON(options) });
	return fetch(form.dataset.finish, { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(key) });
}
// In an iOS or Android app (Capacitor) Google refuses to open, and Telegram returns to the browser: email, phone and passkey stay.
if (globalThis.Capacitor?.isNativePlatform?.()) addEventListener("DOMContentLoaded", () => {
	for (const b of document.querySelectorAll("[data-provider=google],[data-provider=telegram]")) b.remove();
	if (!document.querySelector("[data-provider]")) document.querySelector(".ux-or")?.remove();
});
