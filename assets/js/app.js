// Petit JavaScript du site : 3 choses seulement
// 1. le bouton de thème clair/sombre
// 2. les suggestions pendant qu'on tape dans la recherche
// 3. le bouton "version chromatique" sur la fiche

// ----- 1. Thème -----
var boutonTheme = document.getElementById("theme");
if (boutonTheme) {
    boutonTheme.addEventListener("click", function () {
        var actuel = document.documentElement.dataset.theme;
        if (!actuel) {
            // pas encore choisi : on regarde le thème du système
            actuel = window.matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light";
        }
        var nouveau = actuel === "dark" ? "light" : "dark";
        document.documentElement.dataset.theme = nouveau;
        try { localStorage.setItem("theme", nouveau); } catch (e) {}
    });
}

// ----- 2. Suggestions -----
function activerSuggestions(champ) {
    var liste = document.createElement("ul");
    liste.className = "suggestions";
    liste.hidden = true;
    champ.parentNode.appendChild(liste);

    var minuteur = null;
    var choix = -1; // la suggestion choisie avec les flèches

    function cacher() {
        liste.hidden = true;
        choix = -1;
    }

    function afficher(resultats) {
        liste.innerHTML = "";
        if (resultats.length === 0) { cacher(); return; }
        resultats.forEach(function (p) {
            var li = document.createElement("li");
            var a = document.createElement("a");
            a.href = "/pokemon/" + p.id;

            var img = document.createElement("img");
            img.src = p.image;
            img.alt = "";
            var nom = document.createElement("span");
            nom.textContent = p.nom;
            var petit = document.createElement("small");
            petit.textContent = "#" + String(p.id).padStart(3, "0");

            a.appendChild(img);
            a.appendChild(nom);
            a.appendChild(petit);
            li.appendChild(a);
            liste.appendChild(li);
        });
        liste.hidden = false;
        choix = -1;
    }

    function chercher() {
        var texte = champ.value.trim();
        if (texte === "") { cacher(); return; }
        fetch("/api/suggestions?q=" + encodeURIComponent(texte))
            .then(function (reponse) { return reponse.json(); })
            .then(function (donnees) {
                if (Array.isArray(donnees)) { afficher(donnees); }
            })
            .catch(function () { cacher(); });
    }

    // on attend 200 ms après la dernière touche (pour ne pas surcharger le serveur)
    champ.addEventListener("input", function () {
        clearTimeout(minuteur);
        minuteur = setTimeout(chercher, 200);
    });

    // flèches haut/bas, Entrée et Échap
    champ.addEventListener("keydown", function (e) {
        var liens = liste.querySelectorAll("a");
        if (liste.hidden || liens.length === 0) { return; }

        if (e.key === "ArrowDown" || e.key === "ArrowUp") {
            e.preventDefault();
            if (choix >= 0) { liens[choix].classList.remove("actif"); }
            if (e.key === "ArrowDown") { choix = (choix + 1) % liens.length; }
            else { choix = (choix - 1 + liens.length) % liens.length; }
            liens[choix].classList.add("actif");
        } else if (e.key === "Enter" && choix >= 0) {
            e.preventDefault();
            window.location = liens[choix].href;
        } else if (e.key === "Escape") {
            cacher();
        }
    });

    // on cache la liste quand on clique ailleurs
    document.addEventListener("click", function (e) {
        if (e.target !== champ && !liste.contains(e.target)) { cacher(); }
    });
}

document.querySelectorAll("input[data-suggest]").forEach(activerSuggestions);

// ----- 3. Version chromatique -----
var bouton = document.getElementById("bouton-shiny");
var image = document.getElementById("image-pokemon");
if (bouton && image) {
    var chromatique = false;
    bouton.addEventListener("click", function () {
        chromatique = !chromatique;
        image.src = chromatique ? image.dataset.shiny : image.dataset.normal;
        bouton.textContent = chromatique ? "Voir la version normale" : "✨ Voir la version chromatique";
    });
}
