# Qualification externe et conditions de bascule

[MIG-F02](https://github.com/kitsunium/framework/issues/3) · [ADR 0001](https://github.com/kitsunium/framework/issues/2#issuecomment-7877019984) · [sources et scénarios S02](https://github.com/kitsunium/sdk/tree/6d9e3ec42d673cd12b31be813502042f5ed48700/docs/migration/reference) · [affectations S01](https://github.com/kitsunium/sdk/tree/6d9e3ec42d673cd12b31be813502042f5ed48700/docs/migration)

## Mode d’emploi

La référence SDK est `12382916293b103da4751c8dd2f24e1276f8c65b`, le second relevé est `7458ef6cbb328aed085cbc828423c6221f21e685`. Le guide de répétition et les rapports ont été intégrés dans `6d9e3ec42d673cd12b31be813502042f5ed48700`. Les commandes du guide s’exécutent depuis ce dernier arbre qui contient les deux objets Git. Garder les sorties dans des répertoires neufs. Le premier commit Framework prévu en F03 intègre ce document. Il ne valide pas les futures implémentations.

Pour chaque ligne, le client cible est un paquet autonome du module de test `example.org/qualification`, créé hors des deux clones. Le scénario prend le nom de la première colonne. Les sept noms de clients renvoient à `testdata/<nom>/client.go` et à `run.mjs`. Les quinze autres noms renvoient au triplet paquet, test Go et résultat dans `scenarios.tsv`, exécuté par `scenarios.mjs`. Les tests internes de la source restent côté source. Pour un format privé, le propriétaire cible ajoute un test interne sur le même vecteur et le produit externe contrôle l’effet public. Ne fournir aucun accès spécial au client.

| Scénario source et cible | Propriétaires | Sortie au plus tard | Résultat et preuve spécifique |
|---|---|---|---|
| cli | F12 F13 F14 | J3 | Produit CLI, sortie exacte `ok\n`, statut 0, aucune écriture parasite. |
| cli-missing | F14 | J3 | Produit déclarant le stockage sans fournisseur, statut 78, stdout vide et import manquant sur stderr. |
| tcp | F08 | J2 | Écho IPv4 éphémère, deux écritures, lecture complète des quatre octets `ping` indépendamment des découpages. |
| tcp-drain | F08 | J2 | Annuler après l’écho, observer le drainage et la fin, réutiliser le port. |
| http | F09 | J2 | Refuser l’absence de choix de sécurité avant écoute. Avec le clair explicite, GET /status en HTTP/1.1 rend 200, text/plain et `ready`. |
| http-tls | F09 | J2 | Le client en clair échoue sur le groupe TLS. Témoins positifs HTTPS 1.1 et ALPN h2. Joindre les protocoles négociés. |
| codec | S06 F07 | J2 | Client JSON, aller-retour exact de `{"Value":42}`, refus de `{` seul. |
| json-golden | F07 | J2 | Comparer chaque vecteur de `pkg/v1/data/codec/testdata/json-golden` et son décodage. Joindre le premier octet divergent. |
| queue | S07 F16 | J3 | Publier `job`, faire correspondre identifiant, contenu et livraison 1. Acquitter par reçu, vérifier le vide. |
| queue-lease | F16 | J3 | Laisser expirer le bail, relivrer. L’ancien reçu échoue et laisse la nouvelle livraison intacte. |
| store | S07 F14 | J3 | Insérer a=42, refuser le doublon a=43, fermer puis rouvrir le même volume et relire 42. |
| store-journal | S07 F14 S12 | J4 | Sur deux copies tronquer la fin puis altérer un enregistrement complet. Distinguer une fin incomplète d’une corruption. Vérifier le journal en J1, le magasin en J3 et le support Raft en J4. |
| cluster | F23 F24 F25 F26 F27 | J4 | Même machine d’accumulation et commande `abc`. Après application, somme 3 chez chacun des trois votants. Ne réessayer automatiquement qu’un refus certain de non-leader. |
| wire-frame | F23 | J4 | Client du protocole et test interne associé, en-tête puis entrées identiques octet pour octet à la trame complète. |
| snapshot-v2 | F24 | J4 | Lire les anciennes métadonnées v2 et confronter les valeurs restaurées à la source. |
| snapshot-v3 | F24 | J4 | Retourner chaque bit des métadonnées v3 séparément. Chaque image altérée est refusée sans toucher à la copie valide. |
| snapshot-v4 | F24 | J4 | Charger v4 et contrôler les sessions, y compris le rejeu sans effet supplémentaire. |
| cluster-election | F25 F27 | J4 | Valider une écriture, arrêter le leader, élire un successeur, relire et valider une autre écriture. |
| cluster-partition | F27 | J4 | Rejouer la borne de temps simulée et la graine, puis partitionner les processus réels, vérifier la minorité et la convergence après réunion. |
| cluster-storage | F24 | J4 | Injecter un défaut de persistance sur un nœud. Il cesse de servir et ne confirme pas l’écriture. |
| cluster-install | F24 | J4 | Interrompre la publication de l’image, redémarrer, reprendre l’installation et vérifier données, index et sessions. |
| cluster-tcp | F27 | J4 | Refaire le test TCP avec certificats synthétiques et répertoires disjoints, puis trois processus TCP distincts. Joindre identités, journaux et chronologie. |

## Lots complémentaires et répétitions

Les numéros de ticket renvoient à [l’ordre commun](https://github.com/kitsunium/framework/issues/1). Les contrats qui traversent plusieurs jalons s’exécutent dès leur disponibilité et à chaque retrait concerné. Joindre à chaque ligne ses sources S01, le test ou le client source, le module et l’API cible, l’entrée, les observations attendues et obtenues et les preuves communes décrites ci-dessous.

| Lots | Sortie | Du scénario de référence au produit cible |
|---|---|---|
| S02 S03 S04 | J1 | CLI, erreurs et ID, clients séparés de primitives. Vérifier la chaîne d’erreurs, champs, nœuds 0, 42 et 1023 et absence du module app. Relier chacun des 1 028 codes et les 2 556 entrées testdata par chemin et empreinte à sa destination ou à la justification de conservation. |
| S05 S06 S07 S09 | J1 | Client TCP minimal puis JSON borné, journal et stockage seuls. Même résultat public que S02, refus au-delà des limites. Comparer les versions sélectionnées par le consommateur mixte CLI et semver, JSON, réseau et données. |
| F03 S08 F04 S09 | J1 | Produit généré depuis les modèles de chaque propriétaire. Deux extractions, génération complète puis incrémentale après changement ciblé. Comparer octets, entrées, temps et fichiers réécrits. Refuser un code en double, un modèle absent et une dépendance non résolue. |
| F05 F06 F07 | J2 | Produit avec port remplacé et deux instances A et B. Une déclaration invalide est refusée avant effet. Prouver l’ordre de démarrage, la santé et le nettoyage inverse après échec. Contrôler le contenu avant et après transformation. |
| F08 F09 S10 F10 F11 | J2 | Réutiliser la commande d’écho des clients TCP et HTTP. Ajouter UDP, HTTPS 1.1, h2 et QUIC. Observer limites de datagramme, fermeture et erreurs par faculté. QUIC échange avec un pair indépendant. Une absence de témoin QUIC dans S02 reste une nouvelle exigence explicite. |
| S11 F15 | J3 | Produit sans puis avec pilote, S3 sans requête à la construction, MySQL sans identifiants dans la description. Exiger en plus SQL réel, reprise de migration et rollback, contrat commun des quatre connecteurs et versions isolées. |
| F12 F13 F14 | J3 | Client CLI et graphe, entrée refusée et code de sortie. Remplacement de port sans mutation du noyau, effet de commande différé au commit extérieur, abandon sans publication, réouverture des données. |
| F16 F17 F18 | J3 | Du reçu de file au courtier réel, agenda, workflow et spool. Remplacement d’une tâche en cours, redémarrage sans double effet, refus permanent en rebut, contrôle des tentatives et de la reprise. |
| F19 F20 | J3 | Exporteur avec stock gzip relu même après désactivation. Distribution absente puis configurée, droits simulés GitLab inclus selon SDK #1708 et #1711. Tester refus et retour arrière sans agir sur un vrai produit. Prouver zéro contact et zéro changement de disque par défaut. |
| F21 F22 | J3 | Service sans socket de notification, attribut obligatoire manquant refusé. Produit inspecté par apptest, Studio absent du profil minimum et sans échantillonneur actif au repos. Vérifier confidentialité et parité des outils. |
| S12 F23 F24 F25 F26 F27 | J4 | Même produit TCP sans profil, puis profil configuré à faux et à vrai. Hors activation, aucune activité pair. Actif, exécuter les contrôles de réplication et de restauration détaillés ci-dessous. |
| F28 S13 | J5 | Exclure l’ancienne racine, les connecteurs et la distribution. Rejouer CLI, graphe, stockage, droits, SQL et SSH. |
| S14 S15 | J5 | D’abord réplication et reprise, puis primitives reclassées et tous les clients app. Vérifier les chemins retirés dans les tests, exemples, chaînes de génération et modules. |
| S16 S17 | J5 | D’abord stockage, files, workflows et pilotes, puis réseau, système, sécurité et supervision. Rejouer le groupe complet après chaque retrait séparé. |
| S18 F29 | J5 | Deux générations et clients minimaux et complets avec le SDK réduit. Comparer les modules publiables, dépendances, documentation et cibles CI avec le manifeste attendu. |
| S19 F30 F31 | J6 | Consommateur des primitives seules, puis produit externe complet sur la paire finale. Rejouer toutes les lignes, comparer les performances, contrôler la restauration et rapprocher les deux bilans. |

## Niveaux indépendants

1. **Local**. Vérifier les origines, références, Go 1.27.5, Node 22.23.2 pour S02, profils, versions et disponibilité des prérequis. Utiliser uniquement des données de test. Lancer les tests du propriétaire puis le produit externe. Les remplacements éphémères vers des extractions immuables sont admis pour ce niveau seul. Un chemin remplacé doit exister et fournir le bon module. Lancer les contrôles de génération, d’imports, de formats, de performances et de panne. Capturer les événements individuels avec `go test -count=1 -p 1 -parallel 1 -json`. Utiliser un seul travailleur par build et sérialiser les essais.
2. **Candidat**. Construire depuis les SHA une distribution de modules avec S09. Vérifier l’inventaire, les versions compatibles, chaque fichier .info, .mod, .zip et leur empreinte par rapport au manifeste transmis indépendamment. Inclure les dépendances nécessaires. Dans un répertoire neuf et un cache vide, imposer `GOENV=off GOWORK=off GOTOOLCHAIN=local GONOPROXY=none` et `GOPROXY=file:///…` pointant sur ce seul proxy, sans secours réseau ou direct. Ne dispenser de la base publique des sommes que les chemins candidats non publiés dont les empreintes sont vérifiées. Fournir les sommes publiques vérifiées des autres dépendances. Aucun `replace`, lien vers un clone ou répertoire vendor. Exécuter `go mod download`, `go mod verify`, `go list -mod=readonly -m -json all`, `go list -mod=readonly -deps -test -json ./...`, `go build -mod=readonly ./...` puis les essais nommés du produit en lecture seule. Supprimer un artefact dans une copie du proxy, recommencer avec un nouveau cache et exiger l’échec.
3. **Publié**. Seulement après autorisation et diffusion effective de chaque produit. Repartir d’un répertoire vide, des versions exactes publiées et du proxy de diffusion normal, sans exception sur les sommes des candidats. Vérifier résolution, tags, manifeste et provenance, rapprocher les modules avec `go version -m` sur les binaires puis refaire les contrôles du candidat. Marquer toute diffusion non autorisée ou absente comme non réalisée. Conserver la qualification du candidat séparément, sans lui attribuer de version publique.

**Plateformes.** Exiger sur Linux amd64 natif les comportements, performances et fautes réelles, un passage de concurrence avec `-race` et CGO actif sur les tests applicables, et une référence de coût séparée sans CGO ni instrumentation. Compiler les variantes portables sur les douze couples de [platforms.sh](https://github.com/kitsunium/sdk/blob/6d9e3ec42d673cd12b31be813502042f5ed48700/scripts/ci/platforms.sh), avec vérification des contraintes par tags. Pour tout comportement spécifique à un système ou à un pilote, vérifier sur le système natif avec le service réel prévu. Distinguer compilation, exécution et capacité indisponible par cellule. Toute cellule requise sans hôte ou service reste incomplète. Les plateformes supplémentaires annoncées doivent avoir leurs preuves propres.

## Vérifications transversales

- **Substitution**. Même commande métier dans deux applications vivantes au même instant dans un seul processus. A conserve le fournisseur standard, JSON structuré ou octets bruts, sans compression. B injecte ses propres fabriques de transport, codec et compression, implémentées par le produit avec les seules interfaces publiques. Instrumenter chaque instance avec un marqueur et des compteurs. Entrelacer les requêtes, vérifier les octets et les compteurs isolés. Arrêter A, prouver que B continue puis l’arrêter. Inverser les choix. Tester doublon de fournisseur, mauvaise capacité, trame invalide et expansion au-delà des limites. Avant validation, aucun port, fichier ou travailleur.
- **Transport**. F11 croise chaque représentation et compression compatible avec TCP, UDP, HTTP/1.1 clair, HTTPS HTTP/1.1, HTTPS HTTP/2 et QUIC. Pour chacun exiger un échange réel, une substitution et un refus, y compris les limites de trame ou datagramme, versions négociées et annulation. Distinguer QUIC et HTTP/3. Documenter les incompatibilités avant essai. Aucun protocole obligatoire ne peut être retiré de la matrice.
- **Dépendances et coût**. Contrôler les imports directs dans toutes les variantes et les graphes transitifs. Jamais de dépendance SDK vers Framework, ni d’import par Framework de sdk/internal, sdk/framework ou sdk/pkg/v1/app, y compris tests et outils. Pour le TCP minimal vérifier aussi symboles, initialisations, fichiers, réseau et goroutines sans Raft, QUIC, Studio, stockage ni distribution. Répéter neuf processus neufs, une trace distincte, sur la même machine et avec les mêmes outils que la source remesurée. Appliquer les plafonds S02, médiane + max(3 MAD, tolérance), temps 10 %, allocations et octets alloués 5 %, binaire 2 %, nombre de paquets et goroutines 0 %. Comparer les noms après correspondance explicite S01. Garder les rapports bruts. Pour une mesure nouvelle comme le débit, fixer charge, nombre de requêtes, borne et dispersion sur la source avant de comparer. Aucune révision opportuniste du budget.
- **Raft**. Une seule valeur booléenne change entre les deux exécutions du profil équipé avec identité, pairs, stockage et machine déterministe valides. Trois processus, ports pairs distincts des ports clients, trois répertoires, temps réel et coupure réseau effective limitée au banc de test. Écrire via un suiveur, attendre l’application et lire avec confirmation. Perdre une réponse puis rejouer la même requête et vérifier une seule application. Tuer le leader, élire, écrire. Isoler la minorité, distinguer absence de majorité et résultat inconnu. Rétablir, comparer positions et empreintes. Redémarrer depuis journal et instantané, refuser une restauration invalide, tester la perte d’un pair. Varier les ordonnancements. Garder graines, chronologie anonymisée, métriques, délais et preuve de nettoyage. Aucune simulation seule ne valide F27.

## Décision de retrait

Chaque résultat comporte SHA des deux produits et du client, versions sélectionnées, plateforme, options, commandes, données synthétiques et empreintes, identifiants attendus et observés, durées, sortie, événements de test, budget, responsable et lien de preuve. Rapprocher les ensembles exacts, sans doublons. Chaque cas exige une réussite explicite avec ses sous-tests et l’assertion du résultat attendu. Le statut global du processus seul ne suffit pas.

| Constat | Décision |
|---|---|
| Chemin ou signature volontairement modifié | Exiger la correspondance, l’exemple migré et la preuve d’équivalence des garanties. |
| Échec reproduit sur la référence | Documenter l’anomalie d’origine, son ticket, son impact et son traitement. Ne jamais en faire un succès. |
| Succès source puis échec cible, perte de garantie ou dépassement | Régression bloquante. Isoler le changement et rejouer les deux côtés après correction. |
| Cas absent, ignoré, en double, sans dépendance, sans plateforme ou sans preuve | Incomplet. Bloquer la qualification du niveau concerné. |
| Nouveau comportement sans équivalent historique | Exiger son propre contrat positif et négatif, ses mesures et sa preuve au jalon prévu. |

Avant tout retrait, F28 fige les SHA et le tableau par chemin S01, y compris exceptions par symbole, tests, données, formats, documentation, outils et modèles. Intégrer le delta des origines depuis S01. Sur une copie jetable du SDK, exclure les anciens chemins, reconstruire le candidat puis le consommateur et rejouer les lignes concernées. Exiger les deux premiers niveaux et tous les contrôles obligatoires du lot, une conversion testée ou un refus explicite des formats incompatibles et une restauration sur copie. Le troisième niveau est distinct et dépend des autorisations. L’autorisation de retrait est explicite par lot. Refaire les mêmes essais après chaque suppression.

En cas d’écart, suspendre les retraits, conserver les rapports et la dernière paire qualifiée avec ses artefacts. Revenir aux deux SHA dans deux extractions neuves, restaurer sur copie isolée et vérifier les empreintes et écritures acquittées. Corriger ou annuler la modification par PR, puis qualifier une nouvelle paire. Ne réécrire aucun tag, ne supprimer aucune donnée ni aucun historique pour réparer. À J0 le point de retour est le SDK intégré et le Framework sans commit, avec l’ADR et la présente décision dans les tickets.

## Preuves J0 du 20 décembre 2026

SDK `6d9e3ec42d673cd12b31be813502042f5ed48700`, arbre Git `d7ba66035a9c33a514df2ec8d911dd1b64d266e8` identique à la tête qualifiée de #1710. Aucune branche Framework à cette date. [S02 intégré et rejoué](https://github.com/kitsunium/sdk/issues/1685#issuecomment-7877331878). Les sept clients et quinze scénarios ont une ligne unique. J’ai rapproché les identifiants des deux jeux de rapports, des sept dossiers de client et du TSV, les propriétaires et tickets de nettoyage des 424 paquets, 1 169 exceptions et 12 lots de fichiers communs, ainsi que les 46 tickets restants du pilote. Les contrôles ont rejeté doublon, suppression d’un client, mauvais propriétaire, résultat ignoré et module absent de la liste des 33. Avec un cache vide, un module `example.org/qualification` et un proxy de fichiers vide, `go mod download` de `github.com/kitsunium/sdk/pkg/v1/errs@v0.6.0` a bien échoué sur le .mod absent sans repli. Il s’agit du contrôle négatif, la résolution positive de la paire candidate relève de S09 puis F11.

Sous Linux amd64, Go 1.27.5, `CGO_ENABLED=0 GOMAXPROCS=1 GOFLAGS=-p=1 GOPROXY=off`, 19 tests source complémentaires et 55 sous-tests réussis, zéro ignoré. Pour chaque ligne ci-dessous, depuis la racine SDK avec son go.work, utiliser `go test -json -count=1 -p 1 -parallel 1 -run '^(Nom1|Nom2)$' ./paquet` en remplaçant les noms avec la sélection exacte de la ligne. Le premier lancement de genindex depuis la racine a échoué car ce module auxiliaire est indépendant. Pour cette seule ligne, exécuter `cd tools/genindex && GOWORK=off go test -json -count=1 -p 1 -parallel 1 -run '^Test_errorCodesRefuses$' .`.

```text
pkg/v1/errs TestWrapPreservesChain
pkg/v1/app/id TestNewSnowflakeExplicitNode
pkg/v1/net/server TestTheShortestUsefulServer
pkg/v1/data/codec TestNewBoundedDecoderRefusesPastTheCeiling
tools/genindex Test_errorCodesRefuses
third-party/aws/vfs/s3 TestNewBuildsAFilesystemWithoutSendingARequest
framework/internal/app TestReplaceAPortOrItsImplementation TestReplaceProblemsRefuseTheStart TestAKeyedCommandsEffectsWaitForTheOuterCommit
pkg/v1/app/cli TestExecuteReportsAConstructionRefusal
framework/connectors/mysql TestDescribeSaysWhereNeverWho
internal/service/app/scheduler TestOverlapReplaceCancelsTheRunStillGoing
internal/service/app/mail/spool TestAPermanentRefusalIsDeadLetteredAtOnce
internal/service/app/forward TestSendEncodedDrainsAGzipBacklogWithCompressOff
framework/internal/service/entitlement Test_Service_ciSeat_GitLab
pkg/v1/security/authz TestAnOmittedAttributeRefusesThroughTheFacade
pkg/v1/proc/systemd/notify TestNotifyNoopWhenUnset
framework/internal/app/studioengine TestNoSamplerNoProcess
framework/app/apptest TestADiskRunsTheProductAsProductionDoes
```

La preuve porte sur la couverture du plan et les témoins source. Aucun serveur cible, pilote distant, déploiement, tag Framework ou retrait n’est qualifié ici. Le contrôle MySQL vérifie la description, le contrôle S3 la construction sans requête et le contrôle GitLab emploie un serveur de test. Pour corriger cette décision, publier une révision liée à F02, mettre à jour le document et son index dans F03 puis requalifier les lignes touchées avant toute bascule.
