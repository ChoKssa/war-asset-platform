# WarAsset - Documentation du Projet

## 📋 Table des matières

1. [Vue d'ensemble](#vue-densemble)
2. [Architecture](#architecture)
3. [Installation](#installation)
4. [Contrats intelligents](#contrats-intelligents)
5. [Frontend](#frontend)
6. [Backend](#backend)
7. [Déploiement](#déploiement)
8. [Tests](#tests)
9. [Utilisation](#utilisation)
10. [Structure du projet](#structure-du-projet)

---

## 🎯 Vue d'ensemble

**WarAsset** est une plateforme Web3 permettant la tokenisation et l'échange de figurines physiques (miniatures de wargame) sur la blockchain. Le projet combine des contrats intelligents Solidity avec une interface utilisateur React moderne pour créer un marketplace sécurisé et conforme aux réglementations.

### Fonctionnalités principales

- **Tokenisation d'actifs physiques** : Conversion de figurines physiques en NFTs (ERC-721)
- **Marketplace décentralisé** : Échange de NFTs via un token ERC-20 (WAT - War Asset Token)
- **Système de conformité** : Whitelist et blacklist pour contrôler les participants
- **Oracle de prix** : Intégration avec Uniswap V3 pour obtenir des prix TWAP fiables
- **Interface utilisateur moderne** : Dashboard, marketplace, gestion de portefeuille
- **Gestion administrative** : Panel admin pour la vérification et la gestion des dépôts

---

## 🏗️ Architecture

Le projet est structuré en trois composants principaux :

```
epitech/
├── contracts/     # Contrats Solidity (Foundry)
├── front/         # Interface React/TypeScript (Vite)
└── backend/       # API + indexer blockchain (Go)
```

### Stack technique

**Contrats :**
- Solidity 0.8.33
- Foundry (Forge, Anvil, Cast)
- OpenZeppelin Contracts
- Uniswap V3

**Frontend :**
- React 18
- TypeScript
- Vite
- Tailwind CSS
- Radix UI
- React Hook Form

**Backend :**
- Go 1.25
- Gin (API HTTP)
- GORM + PostgreSQL
- go-ethereum (RPC, lecture d'événements)
- Services Mailgun (OTP) + Pinata (IPFS)

---

## 🚀 Installation

### Prérequis

- Node.js 18+
- Foundry (forge, anvil, cast)
- Go 1.25+
- Docker & Docker Compose
- Git

### Installation de Foundry

```bash
curl -L https://foundry.paradigm.xyz | bash
foundryup
```

### Installation des dépendances

**Contrats :**
```bash
cd contracts
forge install
```

**Frontend :**
```bash
cd front
npm install
```

**Backend :**
```bash
cd backend
go mod download
```

### Variables d'environnement

Le backend et le `docker-compose.yml` utilisent des variables d'environnement (base de données, secrets JWT/OTP, RPC EVM, adresses de contrats, services externes).

Variables principales utilisées :
- `DATABASE_URL`, `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB`, `POSTGRES_PORT`
- `API_PORT`, `HTTP_SECRET`, `JWT_ISSUER`, `OTP_SECRET`
- `RPC_URL`, `BACKEND_PRIVATE_KEY`
- `COMPLIANCE_REGISTRY`, `ORACLE`, `WAT`, `USDC`, `MINIATURE_NFT`, `MARKETPLACE`
- `MAILGUN_API_KEY`, `MAILGUN_DOMAIN`, `MAILGUN_FROM`
- `PINATA_API_KEY`, `PINATA_API_SECRET`, `PINATA_JWT`, `PINATA_GATEWAY_BASE`

---

## 📜 Contrats intelligents

### ComplianceRegistry

Système de conformité centralisé utilisant une whitelist et une blacklist.

**Fonctionnalités :**
- Gestion des opérateurs (owner peut désigner des opérateurs)
- Whitelist : liste des adresses autorisées
- Blacklist : liste des adresses interdites
- `isAllowed()` : vérifie qu'une adresse est whitelistée ET non blacklistée

**Fichier :** `contracts/src/ComplianceRegistry.sol`

### WarAssetToken (WAT)

Token ERC-20 avec conformité intégrée pour les transactions.

**Caractéristiques :**
- Nom : "War Asset Token"
- Symbole : "WAT"
- 18 décimales
- Mint/Burn contrôlés (owner ou opérateurs du registry)
- Tous les transfers vérifient la conformité (expéditeur ET destinataire)

**Fichier :** `contracts/src/WarAssetToken.sol`

### MiniatureNFT

NFT ERC-721 représentant une figurine physique.

**Caractéristiques :**
- Nom : "Miniature NFT"
- Symbole : "MINI"
- TokenURI stocké on-chain
- Mint contrôlé (owner ou opérateurs)
- Transfers soumis à conformité

**Fichier :** `contracts/src/MiniatureNFT.sol`

### Marketplace

Marketplace à prix fixe pour échanger des NFTs contre WAT.

**Fonctionnalités :**
- Création d'annonces (NFT mis en escrow)
- Achat direct
- Annulation d'annonces
- Vérification de prix minimum via oracle
- Tous les participants doivent être conformes

**Fichier :** `contracts/src/Marketplace.sol`

### Oracle

Oracle de prix basé sur Uniswap V3 TWAP (Time-Weighted Average Price).

**Fonctionnalités :**
- Calcul de prix TWAP depuis une pool Uniswap V3
- Fenêtre TWAP configurable
- Conversion WAT → USDC
- Gestion de la cardinalité des observations

**Fichier :** `contracts/src/Oracle.sol`

### MockUSDC

Token ERC-20 mock pour les tests et le développement.

**Caractéristiques :**
- 6 décimales (comme USDC réel)
- Mintable par le owner

**Fichier :** `contracts/src/MockUSDC.sol`

---

## 🎨 Frontend

### Structure des pages

- **Landing Page** : Page d'accueil avec présentation du projet
- **Marketplace** : Liste et recherche de NFTs disponibles
- **Asset Detail** : Détails d'une figurine spécifique
- **Dashboard** : Vue d'ensemble pour l'utilisateur (figurines possédées, annonces)
- **Wallet** : Gestion du portefeuille et du solde WAT
- **Deposit Flow** : Processus de dépôt d'une figurine physique
- **Admin Dashboard** : Panel d'administration pour gérer les dépôts
- **Auth Page** : Authentification (email + wallet)

### Composants principaux

- `Navigation` : Barre de navigation principale
- `FigurineCard` : Carte d'affichage d'une figurine
- `RarityBadge` : Badge de rareté
- `StatusBadge` : Badge de statut
- `DepositFlow` : Flux de dépôt
- `AdminDashboard` : Dashboard administrateur

### Contexte d'authentification

Le projet utilise un contexte React pour gérer l'authentification :
- Rôles : `user` ou `admin`
- Persistance via localStorage
- Protection des routes admin

**Fichier :** `front/src/contexts/AuthContext.tsx`

### Types TypeScript

Les types principaux sont définis dans `front/src/types/index.ts` :
- `Figurine` : Représentation d'une figurine
- `RarityLevel` : Niveaux de rareté
- `AssetStatus` : Statuts des actifs
- `Deposit` : Dépôt de figurine
- `Transaction` : Historique des transactions

---

## ⚙️ Backend

Le backend est opérationnel et composé de trois binaires Go :

- `cmd/migrate` : exécute les migrations PostgreSQL
- `cmd/api` : expose l'API HTTP (auth, wallets, tokenisation, marketplace, admin)
- `cmd/indexer` : indexe les événements on-chain (transfers, marketplace, snapshots oracle)

### API Routes

La liste complète des routes est documentée dans `backend/API_ROUTES.md`.

Routes système :
- `GET /health`
- `GET /ready`

Préfixe API :
- `/api` (auth, user, tokenization, nfts, marketplace, admin)

---

## 🚢 Déploiement

### Déploiement des contrats

Le script de déploiement est dans `contracts/script/Deploy.s.sol`.

**Configuration :**
1. Créer un fichier `.env` avec votre clé privée :
   ```
   PRIVATE_KEY=0x...
   ```

2. Déployer sur Base Sepolia :
   ```bash
   cd contracts
   forge script script/Deploy.s.sol:Deploy --rpc-url https://sepolia.base.org --broadcast --verify
   ```

**Contrats déployés dans l'ordre :**
1. ComplianceRegistry
2. MockUSDC
3. WarAssetToken
4. MiniatureNFT
5. Oracle
6. Marketplace

**Configuration post-déploiement :**
- Le déployeur est automatiquement whitelisté
- Le marketplace est whitelisté
- Les adresses Uniswap V3 sont whitelistées

Les adresses de déploiement sont sauvegardées dans `contracts/deployments/base-sepolia.json`.

### Configuration de l'Oracle

Après le déploiement, configurer l'oracle :
1. Créer/identifier une pool Uniswap V3 WAT/USDC
2. Appeler `oracle.setPool(address(pool))`
3. Augmenter la cardinalité si nécessaire : `oracle.increaseObservationCardinalityNext(uint16)`

### Déploiement du frontend

```bash
cd front
npm run build
# Déployer le dossier dist/ sur votre hébergeur (Vercel, Netlify, etc.)
```

### Déploiement backend (Docker Compose)

Depuis la racine du projet :

```bash
docker compose up --build
```

Services lancés :
- `db` (PostgreSQL)
- `migrate` (migrations)
- `api` (API backend)
- `indexer` (indexation blockchain)

---

## 🧪 Tests

### Exécuter les tests

```bash
cd contracts
forge test
```

### Tests avec verbosité

```bash
forge test -vvv
```

### Tests couverts

- `ComplianceRegistry.t.sol` : Tests du registre de conformité
- `WarAssetToken.t.sol` : Tests du token WAT
- `MiniatureNFT.t.sol` : Tests des NFTs
- `Marketplace.t.sol` : Tests du marketplace
- `MockUSDC.t.sol` : Tests du token mock

### Coverage

```bash
forge coverage
```

### Tests backend

```bash
cd backend
go test ./...
```

---

## 💻 Utilisation

### Développement local

**Lancer Anvil (blockchain locale) :**
```bash
anvil
```

**Déployer en local :**
```bash
cd contracts
forge script script/Deploy.s.sol:Deploy --rpc-url http://localhost:8545 --broadcast
```

**Lancer le frontend :**
```bash
cd front
npm run dev
```

**Lancer le backend en local (sans Docker) :**
```bash
cd backend
go run ./cmd/migrate
go run ./cmd/api
# Dans un second terminal
go run ./cmd/indexer
```

### Workflow utilisateur

1. **Dépôt d'une figurine :**
   - L'utilisateur envoie sa figurine physique
   - L'admin vérifie et authentifie la figurine
   - Un NFT est minté et attribué à l'utilisateur

2. **Mise en vente :**
   - L'utilisateur crée une annonce sur le marketplace
   - Le NFT est mis en escrow
   - Prix fixe en WAT

3. **Achat :**
   - Un acheteur paie en WAT
   - Le NFT est transféré à l'acheteur
   - Le vendeur reçoit les WAT

### Commandes utiles

**Formatage du code Solidity :**
```bash
forge fmt
```

**Snapshot de gas :**
```bash
forge snapshot
```

**Interaction avec les contrats (Cast) :**
```bash
cast call <CONTRACT_ADDRESS> "functionName()" --rpc-url <RPC_URL>
```

---

## 📁 Structure du projet

```
epitech/
├── contracts/
│   ├── src/
│   │   ├── ComplianceRegistry.sol      # Registre de conformité
│   │   ├── WarAssetToken.sol            # Token ERC-20 WAT
│   │   ├── MiniatureNFT.sol             # NFT ERC-721
│   │   ├── Marketplace.sol              # Marketplace
│   │   ├── Oracle.sol                   # Oracle de prix
│   │   ├── MockUSDC.sol                 # Token mock USDC
│   │   └── uniswap/                     # Bibliothèques Uniswap V3
│   ├── test/                            # Tests Foundry
│   ├── script/                          # Scripts de déploiement
│   ├── deployments/                     # Adresses déployées
│   ├── foundry.toml                     # Configuration Foundry
│   └── remappings.txt                   # Remappings Solidity
│
├── front/
│   ├── src/
│   │   ├── components/                  # Composants React
│   │   │   ├── ui/                      # Composants UI (shadcn/ui)
│   │   │   ├── landing-page.tsx
│   │   │   ├── marketplace-page.tsx
│   │   │   ├── dashboard-page.tsx
│   │   │   ├── admin-dashboard.tsx
│   │   │   └── ...
│   │   ├── contexts/                    # Contextes React
│   │   │   └── AuthContext.tsx
│   │   ├── types/                       # Types TypeScript
│   │   │   └── index.ts
│   │   ├── lib/                         # Utilitaires
│   │   │   ├── mock-data.ts
│   │   │   └── mock-deposits.ts
│   │   ├── App.tsx                      # Composant principal
│   │   └── main.tsx                     # Point d'entrée
│   ├── package.json
│   └── vite.config.ts
│
├── backend/
│   ├── cmd/                             # Entrées: api, indexer, migrate
│   ├── internal/api/                    # Routes, handlers, middleware
│   ├── internal/database/               # Modèles, repo, migrations
│   ├── internal/evm/                    # Intégration blockchain EVM
│   ├── internal/indexer/                # Indexation des événements on-chain
│   ├── API_ROUTES.md                    # Documentation des endpoints
│   ├── go.mod                           # Dépendances Go
│   └── Dockerfile
│
└── README.md                            # Cette documentation
```

---

## 🔐 Sécurité

### Bonnes pratiques implémentées

- **ReentrancyGuard** : Protection contre les attaques de réentrance
- **Ownable** : Contrôle d'accès basé sur la propriété
- **Compliance checks** : Vérifications de conformité sur tous les transfers
- **Oracle TWAP** : Protection contre la manipulation de prix
- **Escrow** : NFTs mis en escrow lors des annonces

### Points d'attention

- Le système de conformité est centralisé (whitelist/blacklist)
- L'oracle nécessite une pool Uniswap V3 avec suffisamment de liquidité
- Les opérateurs du ComplianceRegistry ont des privilèges élevés

---

## 📚 Ressources

- [Documentation Foundry](https://book.getfoundry.sh/)
- [OpenZeppelin Contracts](https://docs.openzeppelin.com/contracts/)
- [Uniswap V3 Documentation](https://docs.uniswap.org/)
- [Design Figma](https://www.figma.com/design/qY5wLzZLsnLfPH1d5QAJIk/Web3-Marketplace-UI-UX-Design)

---

## 🤝 Contribution

Pour contribuer au projet :

1. Fork le repository
2. Créer une branche pour votre fonctionnalité
3. Faire vos modifications
4. Ajouter des tests
5. Soumettre une pull request

---

## 📝 Licence

MIT License

---

## 👥 Auteurs

Projet développé dans le cadre d'Epitech.

---

**Note :** Cette documentation est en constante évolution. N'hésitez pas à la mettre à jour au fur et à mesure des développements.
