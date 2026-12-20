# ADR 0001 · Composer chaque application à partir de fournisseurs explicites

**Décision adoptée le 20 décembre 2026 pour la migration.** Référence [MIG-F01](https://github.com/kitsunium/framework/issues/2), [inventaire intégré](https://github.com/kitsunium/sdk/tree/7458ef6cbb328aed085cbc828423c6221f21e685/docs/migration). Ce texte est la décision de J0. F03 la reprend dans `docs/adr/0001-composition.md` et dans l’index du premier commit du dépôt. Les chemins ci-dessous sont relatifs à `github.com/kitsunium/framework`. Les noms de paramètres décrivent un contrat, les signatures Go seront testées dès F05.

## Contexte et alternatives

Dans le SDK, les pilotes, le graphe du produit, les options et leurs moteurs se côtoient. Leurs tests montrent qu’une déclaration sans moteur doit être refusée et qu’un petit produit doit pouvoir exclure le stockage, Studio et l’export OTLP de son binaire. Les règles de chargement doivent aussi tenir pour deux applications du même processus.

Une façade qui importe tous les moteurs les rendrait présents même quand la configuration les désactive. Un registre global alimenté par les imports rendrait deux applications dépendantes des mêmes décisions. Un type réseau unique imitant un flux ferait perdre la limite des datagrammes et le cycle de vie des sessions. Nous retenons des fabriques passées à chaque instance et des contrats distincts par capacité. Le produit assume des imports explicites et la validation de son profil. Le coût accepté est une suite de conformité par famille de fournisseurs.

## Limites et sens des dépendances

- Le produit importe les paquets Framework choisis et peut appeler directement les primitives SDK. Le Framework ne dépend du SDK que par ses API publiques. Un fournisseur produit doit pouvoir compiler hors des deux arborescences. Les imports directs de `sdk/internal`, `sdk/framework`, `sdk/pkg/v1/app` et leurs sous-paquets sont interdits, y compris pour les générateurs, exemples et tests cibles. Une primitive publique peut utiliser l’implémentation privée de son propre SDK. Le SDK ne dépend jamais du Framework.
- Une primitive n’impose aucune politique de produit ou mise en route. S04 déplace les mécanismes partagés vers `pkg/v1/{id,events,lock,validation}`. Avant tout portage, S03–S09 exposent et qualifient les manques. Interdiction de copier un moteur du SDK pour pallier un contrat manquant. Les tests de la référence historique restent du côté source.
- Dans le Framework, le produit ou son profil assemble les adaptateurs autour du consommateur. Le consommateur définit ses petites interfaces publiques. Les adaptateurs importent ces contrats. Le cœur ignore les implémentations. Les fournisseurs tiers utilisent uniquement ces types publics. Les dépendances de fournisseurs externes vivent dans des modules distincts, sans chemin de remplacement sur disque dans une version publiée.

| Branche | Responsabilité | Limite |
|---|---|---|
| `app`, `internal/app`, `internal/app/plug` | Décrire, résoudre, valider, coordonner et fermer | Câblage privé. Aucun pilote, protocole concret, état global ou travail au chargement |
| `model` et `model/internal/core` | Reprendre le graphe produit, ses identifiants, ses projections et formats | Données et invariants, sans démarrage ni dépendance sur les moteurs. Réutiliser les primitives d’identifiants et d’erreurs |
| `app/config`, `app/lifecycle`, `app/health` | Sources de configuration, budgets, annulation et état du service | Horloge et journal fournis par instance. Aucune valeur secrète dans le graphe inspectable |
| `app/server`, `app/server/http`, profils et adaptateurs importables | Ports réseau, commande commune, représentation et transformation | Séparer connexion, paquet, requête et session. Isoler QUIC et les moteurs optimisés |
| `app/{cli,store,queue,stream,jobs,workflow,mail,…}`, `connectors/*`, `providers/*` | Modules métier, façades et adaptateurs sélectionnés | Pilotes SQL, SSH, courtiers et services externes restent optionnels. Moteurs privés selon S01 |
| `telemetry`, `telemetry/export`, `app/otlp`, `observe/logger/writer` | Reprendre la télémétrie du produit et les sorties concrètes | Un observateur injecté suffit au cœur. Aucun export, échantillonnage ou connexion forcé |
| `distribution/{entitlement,gate,git,selfupdate}` | Activer séparément droits, contrôle, provenance et mise à jour | Aucun accès réseau, disque ou binaire au repos. Lecture de la version embarquée conservée dans le SDK |
| `consensus`, `consensus/{machine,storage,node}` et profil Raft | Protocole, journal, machine et nœud | Ports pairs et clients séparés. Aucune dépendance du serveur TCP minimal sur la réplication |
| `app/apptest`, `e2e`, consommateurs externes | Doubles, matrices, tests de produits et mesures | Module de consommation hors organisations, sans import privé. Outils et Studio séparés de l’exécutable minimal |

Les cibles détaillées, y compris les chemins privés `internal/core` et `internal/service`, sont celles des tables S01. Leurs frontières de visibilité restent locales au Framework. Aucun contrat requis d’un tiers ne peut mentionner un type inaccessible.

## Contrat de composition F05–F11

1. Le produit importe un profil et lui passe une commande métier. Un profil local sans serveur ne tire aucun moteur réseau. Le profil serveur simple importe uniquement l’adaptateur TCP et les octets bruts. Le chemin structuré fournit JSON. Compression désactivée par défaut. Les autres formats, gzip et les fournisseurs optimisés sont des imports séparés.
2. Chaque capacité s’exprime par un contrat appartenant à son consommateur. L’instance reçoit une fabrique qui décrit les capacités, valide ses options sans effectuer d’entrées-sorties et crée ses ressources pendant le démarrage. Priorité décroissante pour une clé donnée, surcharge d’instance, profil sélectionné, défaut documenté du profil. Deux déclarations de même priorité sont une erreur. Remplacer un fournisseur sur A ne modifie ni B ni la commande.
3. Le plan résout les dépendances avant toute ouverture. Une option inconnue, un cycle, une clé absente, un fournisseur incompatible, une version imposée indisponible ou une option non prise en charge produisent un refus contextualisé. Aucun repli implicite. La validation structurelle précède les lectures externes. Résoudre explicitement les sources de secrets dans la phase de préparation autorisée, vérifier leurs valeurs avant de démarrer le service. Figer les valeurs du plan et rendre visibles la provenance et les capacités, jamais les secrets.
4. Démarrer en ordre topologique. Chaque ressource acquise a un responsable de fermeture. En cas d’échec, annuler et fermer dans l’ordre inverse, conserver la première cause et les erreurs de nettoyage. Signaler l’adresse réelle, distinguer disponibilité et vitalité. L’arrêt répété est sans effet supplémentaire, le redémarrage construit une autre instance. Une ressource prêtée reste au prêteur sauf transfert explicite.
5. Le transport traduit ses entrées en commandes avec contexte, métadonnées et charge bornée. La réponse suit encodage, compression négociée, puis délimitation par le transport. Inverser les opérations à la réception. Borner également la taille décompressée, propager l’annulation et la pression du récepteur. Distinguer une option absente, une option invalide et une négociation impossible. Aucun détail privé des erreurs ne traverse le réseau.

| Port du consommateur | Garanties exigées de l’adaptateur |
|---|---|
| Flux | Accepter puis lire, écrire et fermer une connexion. Délimiter les messages, réassembler les fragments et terminer les écritures partielles. |
| Datagramme | Recevoir une unité avec son adresse et répondre au pair. Détecter le dépassement de taille. Aucune hypothèse de session, ordre, unicité ou livraison. |
| Requête | Méthode, chemin, en-têtes, corps limité, annulation et réponse avec statut. Chiffrement, version et moteur sont des choix distincts. |
| Session multiplexée | Identité TLS et protocole négocié, plusieurs flux indépendants, clôture d’un flux distincte de celle de la session. QUIC n’active pas HTTP/3. |

### Chemins d’un même traitement

- **TCP local**. Produit → profil TCP → port flux de `app/server` → écouteur standard ou fourni → octets bruts → commande. Écoute éphémère possible. Aucun profil de distribution, stockage, TLS applicatif ou Raft requis.
- **UDP**. Produit → profil UDP → port datagramme → une commande par datagramme avec adresse de retour. Refuser les paramètres réservés aux connexions. Les pertes et doublons restent observables.
- **HTTPS**. Produit → `app/server/http` → port requête → identité TLS fournie → HTTP/1.1 ou HTTP/2 négocié → JSON → commande. HTTP en clair exige un choix explicite. Une identité invalide ou une négociation incompatible avec la version exigée interdit le repli en clair ou vers une version inférieure.
- **TCP répliqué**. Le produit importe le profil Raft une fois et lui fournit identité durable, groupe, pairs ou découverte, écoute des pairs, stockage, machine et exactement un mode parmi création, adhésion et reprise. Avec `Raft=false`, exécution locale sans port de pair, fichier, élection ni travailleur de réplication. Avec `Raft=true`, valider ce profil, restaurer, rattacher, attendre la disponibilité, router au leader et confirmer une écriture après quorum et application. Sans quorum, aucune confirmation de succès. Le serveur ne devine jamais l’état à répliquer. Seules les commandes enregistrées comme réplicables entrent dans la machine déterministe. Une commande non déclarée ne contourne pas le quorum. Le profil importé et inactif peut être lié au binaire. Le produit minimal qui ne l’importe pas doit l’exclure.

La distribution peut s’activer indépendamment de chacun de ces chemins. F26 porte l’option Raft et F27 la preuve sur trois nœuds. Ces chemins décrivent des obligations de conception. Les preuves réseau sont attendues en F11 et F27.

## Décisions historiques et coûts acceptés

Cette décision remplace pour la cible les hypothèses d’implantation des [ADR du SDK](https://github.com/kitsunium/sdk/tree/7458ef6cbb328aed085cbc828423c6221f21e685/docs/adr). Les documents historiques restent intacts.

- **0147**. Conserver le modèle, les codes, leurs plages réservées, les formats du graphe, la séparation entre texte public et diagnostic privé et les pilotes isolés. Le module autonome Framework consomme `pkg/v1/errs`. L’ancienne exception pour `internal/kernel/errs` disparaît.
- **0158**. Transférer les mécanismes de distribution et le connecteur SSH en F20. Conserver les identifiants d’erreurs, la vérification des signatures, les contraintes d’accès réseau et les formats. Utiliser les primitives publiques de signature, validation, version, verrouillage et temps.
- **0171**. Le SDK conserve ses familles de modules et son implémentation privée. Framework a son propre cycle de publication. Les versions publiées sont immuables. Tester la résolution depuis un module externe sans remplacement local.
- **0172 et 0179**. Conserver la séparation vérifiée par le graphe d’imports et les symboles liés, la façade typée sur moteur de stockage non générique, les formats persistés et les effets après validation de la transaction. L’import apporte la fabrique. Le produit la donne à l’instance au lieu de muter un registre au chargement. Une capacité déclarée sans moteur échoue explicitement.
- **Télémétrie**. L’émetteur d’événements typés de F19 reste distinct des primitives de trace SDK. Conserver le schéma fermé, les références du modèle, l’anneau borné, la production sans blocage et le contrôle de zéro allocation. L’exporteur et sa socket privée ne démarrent que sur sélection.

## Ratification, vérification et retour

Cette décision ratifie les [tables de S01](https://github.com/kitsunium/sdk/tree/7458ef6cbb328aed085cbc828423c6221f21e685/docs/migration). Pour chaque fichier, retenir son paquet ancêtre le plus proche, sinon la ligne de ressource commune. Une exception de symbole prime sur son paquet. Le ticket de nettoyage est une garde de retrait ultérieure. Les alias ne créent aucun deuxième propriétaire.

| Table | SDK | Framework | Contrôle |
|---|---:|---:|---|
| Paquets, destination par défaut | 294 | 130 | 424 clés uniques, dont 27 scissions |
| Groupes de ressources | 11 | 1 | 12 clés uniques |
| Exceptions de symbole | 47 | 1 122 | 1 169 clés uniques rattachées à un paquet |

Vérification en lecture seule le 20 décembre 2026. Pour chaque ligne, contrôler que le ticket et celui du retrait appartiennent aux 50 identifiants de [F00](https://github.com/kitsunium/framework/issues/1), que le préfixe du ticket correspond au propriétaire et que la clé est unique. Pour chaque fichier de `git ls-tree -r -z --name-only <révision>`, appliquer la règle d’attribution ci-dessus, compter par clé et comparer les totaux. Sur `123829162`, 10 043 fichiers de paquets et 1 494 ressources, soit 11 537 fichiers et 1 414 répertoires contenant des fichiers. Sur `7458ef6cb`, les 11 558 fichiers et 1 415 répertoires sont couverts. Écarts limités à `framework/internal/app` (+1), `internal/service/net/server` (−1) et `docs` (+21, dont les 12 fichiers du rapport). Les essais avec ticket inexistant, propriétaire dupliqué et exception sans paquet ont tous été rejetés.

Sous Linux amd64, Go 1.27.5, `GOMAXPROCS=1`, `GOFLAGS=-p=1`, SHA SDK `7458ef6cbb328aed085cbc828423c6221f21e685` avec son `go.work`, exécuter à la racine du SDK

```sh
go test -p 1 -parallel 1 -count=1 -json -run '^(TestTheFacadeImportsNoOptInSubsystem|TestTheCoreImportsNoSubsystem|TestTheSmallestProductLinksNoSubsystem|TestAProductThatDeclaresAStoreWithoutItsImportIsRefused|TestAProductThatImportsTheStoresLinksThem|TestAProductCarriesNoTraceOfTheTool)$' ./framework/app
```

Six tests et cinq sous-tests réussis, aucun ignoré. Ils vérifient les imports et symboles de la façade et du noyau, le refus de stockage sans moteur, le cas avec moteur et l’absence de traces d’outillage dans le produit de référence. Source [initgraph](https://github.com/kitsunium/sdk/blob/7458ef6cbb328aed085cbc828423c6221f21e685/framework/app/initgraph_external_test.go) et [notrace](https://github.com/kitsunium/sdk/blob/7458ef6cbb328aed085cbc828423c6221f21e685/framework/app/notrace_external_test.go).

Framework est encore sans commit. Le contrôle de J0 valide les affectations et les contraintes de conception. Les tests de conformité du futur noyau devront notamment démarrer deux instances aux choix opposés, injecter une erreur à chaque étape, prouver l’absence d’effets avant validation et mesurer les symboles des binaires avec et sans option. F28 reste obligatoire avant retrait. Pour revenir sur cette décision, publier une ADR de remplacement, actualiser la matrice et requalifier les lots concernés à partir de la référence SDK. Aucun code transféré à ce stade.
