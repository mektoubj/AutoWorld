# AutoWorld — projet DataDex : fetch & show

## Présentation

**AutoWorld** est un site web de recherche de voitures : on peut parcourir un catalogue de modèles (marque, modèle, première année, type de véhicule),
chercher une voiture, filtrer, choisir le nombre de résultats par page et enregistrer ses voitures préférées.
Il est écrit en **Go** (bibliothèque standard uniquement), **HTML** et **CSS**. Aucun JavaScript : recherche, filtres, pagination et favoris sont gérés côté Go.

Les données viennent de l'API publique **vPIC** de la NHTSA (sans clé). Le site continue de fonctionner si cette API est hors ligne (voir « Gestion des erreurs »).

### Fonctionnalités obligatoires (codées à la main en Go)

| Code | Fonctionnalité | Fichier |
|---|---|---|
| FT1 | Recherche sur la marque, le modèle, l'année et le type (page Recherche) | `recherche.go` |
| FT2 | Filtres cumulables sur 3 propriétés : marque, type, année (min / max) | `filtres.go` |
| FT3 | Pagination, avec choix de 10 / 20 / 30 / 50 résultats par page | `pagination.go` |
| FT4 | Favoris (ajout, suppression), persistants dans un seul fichier `favoris.json` commun à tous les visiteurs | `favoris.go` |

L'API ne sert qu'à récupérer les données brutes : aucun paramètre de recherche, de filtre ou de pagination proposé par l'API n'est utilisé pour ces fonctionnalités.

## Prérequis, installation et lancement

- **Go 1.21 ou plus** (https://go.dev/dl/). Aucune autre dépendance.
- Une connexion internet n'est utile que pour charger les données de l'API : sans elle, le site démarre avec ses données de secours.

```
git clone <adresse du dépôt>
cd <dossier du dépôt>        # celui qui contient main.go et go.mod
go run .
```

Le site est disponible sur http://localhost:8080 (autre port : variable d'environnement `PORT`).
Au premier lancement, les voitures se chargent en arrière-plan (environ une minute) : une bannière s'affiche et la page se rafraîchit toute seule.

Tests : `go test ./...`

## Routes du site

| Méthode | Route | Description |
|---|---|---|
| GET | `/` | Accueil : présentation du site, nombre de voitures et de marques |
| GET | `/catalogue` | Collection : filtres `marque`, `type`, `annee_min`, `annee_max`, pagination `page` et `par_page` (10/20/30/50) |
| GET | `/voiture/{id}` | Détail d'une voiture (ex : `/voiture/bmw-m4`), page 404 si elle n'existe pas |
| GET | `/recherche?q=...` | Résultats d'une recherche texte (+ pagination) |
| GET | `/favoris` | Liste des favoris |
| POST | `/favoris/toggle` | Ajoute ou retire une voiture des favoris (champ `id`), puis revient à la page d'origine |
| GET | `/apropos` | À propos du projet et retour d'expérience (FAQ) |
| GET | `/static/...` | Fichier CSS |

## API utilisée et endpoints exploités

**vPIC (Vehicle Product Information Catalog)**, API publique de la NHTSA (agence américaine de sécurité routière) :
REST, format JSON, sans clé ni quota contraignant. Adresse : `https://vpic.nhtsa.dot.gov/api/vehicles`. Code : `api.go`.

| Endpoint (GET, `?format=json`) | Utilité dans AutoWorld |
|---|---|
| `/GetAllMakes` | Liste de toutes les marques : sert à vérifier que l'API répond et que nos marques existent |
| `/GetVehicleTypesForMake/{marque}` | Types de véhicules d'une marque : on ne demande ensuite que les types qui existent |
| `/GetModelsForMakeYear/make/{marque}/modelyear/{année}/vehicletype/{type}` | Modèles d'une marque pour une année et un type : c'est ce qui remplit le catalogue |

Les modèles d'une même marque trouvés sur plusieurs années et types sont fusionnés : un modèle n'apparaît qu'une fois, avec sa première année et ses types.
Les données concernent surtout le marché américain (12 marques, années-modèles 2010 à 2025 : réglages `marquesCatalogue`, `anneeDebut`, `anneeFin` dans `api.go`).


## Gestion des erreurs

- **API vPIC hors ligne ou en maintenance** : le site utilise `voitures_secours.json` (157 modèles courants, intégrés au programme) et affiche un bandeau. Rien n'est écrit sur le disque : au lancement suivant, le site réessaie l'API.
- **Cache** : quand le chargement depuis l'API est complet, il est mémorisé dans `voitures.json` (fichier généré, ignoré par Git). Les lancements suivants sont instantanés. Supprimez ce fichier pour recharger l'API.
- **Refus de l'API (HTTP 403 / 429)** : les requêtes s'arrêtent, le catalogue incomplet n'est pas mémorisé.
- **Pages d'erreur** : 404 (page ou voiture inconnue), 405 (mauvaise méthode), 500 (erreur interne) s'affichent dans le design du site, avec header et footer. Une erreur imprévue est rattrapée (`avecRecuperation`) : le serveur ne plante pas.
- **Valeurs invalides** (page, année, nombre par page) : remplacées par des valeurs par défaut. Aucun résultat : message explicite.

## Organisation du code

| Fichier | Rôle |
|---|---|
| `main.go` | Démarrage, routes, templates, pages d'erreur |
| `api.go` | Appels à l'API vPIC (3 endpoints) |
| `stockage.go` | Démarrage du catalogue : `voitures.json`, API ou données de secours |
| `voitures.go` | Type `Voiture`, catalogue en mémoire, pages catalogue et détail |
| `recherche.go`, `filtres.go`, `pagination.go`, `favoris.go` | Les 4 fonctionnalités obligatoires |
| `voitures_secours.json` | Données de secours intégrées au programme |
| `templates/`, `static/` | Pages HTML (`layout.html` : header, footer, carte, pagination) et CSS |
| `*_test.go` | Tests (recherche, filtres, pagination, favoris, API simulée, pages, erreurs) |

## Travail avec Git

- Une branche par fonctionnalité (`git checkout -b feat/filtres`), fusionnée dans `main` une fois validée ; `main` doit toujours fonctionner.
- Messages de commit au format [Conventional Commits](https://www.conventionalcommits.org/fr/v1.0.0/) : `feat: ajout du filtre par type`, `fix: ...`, `docs: ...`, `test: ...`.
- Les fichiers générés (`voitures.json`, exécutables) sont ignorés par `.gitignore` ; aucune clé ni token n'est utilisé.
