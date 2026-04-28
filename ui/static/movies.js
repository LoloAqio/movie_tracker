function movieAutocomplete(options) {
    const input = document.querySelector(options.input);
    const resultsBox = document.querySelector(options.results);
    if (!input || !resultsBox) return;

    let searchTimer;

    function releaseYear(movie) {
        if (!movie.release_date) return "";
        return movie.release_date.slice(0, 4);
    }

    function hideResults() {
        resultsBox.classList.add("hidden");
        resultsBox.replaceChildren();
    }

    function renderMessage(message) {
        const item = document.createElement("div");
        item.className = "px-3 py-2 text-sm text-zinc-500";
        item.textContent = message;
        resultsBox.replaceChildren(item);
        resultsBox.classList.remove("hidden");
    }

    function renderMovies(movies) {
        const items = movies.map((movie) => {
            const button = document.createElement("button");
            const title = document.createElement("span");
            const year = releaseYear(movie);

            button.type = "button";
            button.className = "block w-full px-3 py-2 text-left text-sm hover:bg-zinc-100";

            title.className = "font-medium text-zinc-950";
            title.textContent = movie.title;
            button.append(title);

            if (year) {
                const yearText = document.createElement("span");
                yearText.className = "text-zinc-500";
                yearText.textContent = ` (${year})`;
                button.append(yearText);
            }

            button.addEventListener("click", () => {
                options.onSelect(movie, year);
                hideResults();
            });

            return button;
        });

        resultsBox.replaceChildren(...items);
        resultsBox.classList.remove("hidden");
    }

    input.addEventListener("input", () => {
        const query = input.value.trim();
        if (options.onClear) options.onClear();

        clearTimeout(searchTimer);
        if (query.length < 2) {
            hideResults();
            return;
        }

        searchTimer = setTimeout(async () => {
            try {
                const response = await fetch(`/movies/search?q=${encodeURIComponent(query)}`);
                if (!response.ok) {
                    renderMessage("Поиск сейчас недоступен");
                    return;
                }

                const movies = await response.json();
                if (movies.length === 0) {
                    renderMessage("Ничего не найдено");
                    return;
                }

                renderMovies(movies);
            } catch {
                renderMessage("Поиск сейчас недоступен");
            }
        }, 300);
    });
}
