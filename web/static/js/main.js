const input = document.getElementById("urlInput");
const shortenBtn = document.getElementById("shortenBtn");
const result = document.getElementById("result");
const shortUrlEl = document.getElementById("shortUrl");
const copyBtn = document.getElementById("copyBtn");

shortenBtn.addEventListener("click", async () => {
	const url = input.value.trim();
	if (!url) return;

	shortenBtn.disabled = true;
	shortenBtn.textContent = "Обработка...";

	try {
		const res = await fetch("/short_url", {
			method: "POST",
			headers: {
				"Content-Type": "application/json",
			},
			body: JSON.stringify({ url }),
		});

		if (!res.ok) {
			throw new Error();
		}

		const data = await res.json();
		const shortUrl = `${window.location.origin}/${data.data}`;

		shortUrlEl.textContent = shortUrl;
		shortUrlEl.href = shortUrl;

		result.classList.remove("hidden");
	} catch {
		alert("Ошибка при сокращении ссылки");
	} finally {
		shortenBtn.disabled = false;
		shortenBtn.textContent = "Сократить";
	}
});

copyBtn.addEventListener("click", () => {
	navigator.clipboard.writeText(shortUrlEl.href);
	copyBtn.textContent = "Скопировано";
	setTimeout(() => {
		copyBtn.textContent = "Копировать";
	}, 1200);
});
