// Every time the user types, ask the Go server for suggestions
// and show them under the search box.
const input = document.getElementById("search");
const list = document.getElementById("suggestions");

input.addEventListener("input", async () => {
    const query = input.value.trim();
    list.innerHTML = "";
    if (query === "") return;

    try {
        const response = await fetch("/api/search?q=" + encodeURIComponent(query));
        if (!response.ok) throw new Error("status " + response.status);
        const results = await response.json();

        // Ignore old answers if the user kept typing.
        if (input.value.trim() !== query) return;

        if (results.length === 0) {
            addMessage("No results");
            return;
        }
        for (const result of results) {
            const li = document.createElement("li");
            const link = document.createElement("a");
            link.href = "/artist/" + result.id;
            link.textContent = result.text + " - " + result.type;
            li.appendChild(link);
            list.appendChild(li);
        }
    } catch (err) {
        addMessage("Search is not available right now");
    }
});

function addMessage(text) {
    list.innerHTML = "";
    const li = document.createElement("li");
    const span = document.createElement("span");
    span.textContent = text;
    li.appendChild(span);
    list.appendChild(li);
}
