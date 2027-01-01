---
id: cippe-l-5Cb
exam: cippe
lang: fr
title: "Ciblage comportemental en ligne et technologies publicitaires"
summary: "Explique comment l'article 5, paragraphe 3 de la directive ePrivacy, les lignes directrices du CEPD sur la portée technique et le ciblage sur les médias sociaux, et les règles du RGPD sur le profilage s'appliquent aux cookies, aux SDK et à la publicité programmatique, et où la chaîne de consentement se rompt."
review:
  expert: { by: "Hermes French technical review AI", date: "2027-01-01" }
  second: { by: "Hermes French editorial review AI", date: "2027-01-01" }
status: published
---

:::brief L'audit programmatique de Wren News

Wren News publie un site d'actualités gratuit financé par la publicité. Sa bannière de consentement indique que continuer à naviguer vaut accord pour les cookies, et l'équipe des opérations publicitaires exploite une série de balises : une plateforme de gestion du consentement, une plateforme côté offre, trois pixels d'analyse et un kit de développement logiciel dans l'application mobile. Le directeur commercial veut la liste de toutes les sociétés qui reçoivent des données sur les visiteurs. Un audit client constate qu'une demande d'enchère accompagnée d'un identifiant de cookie quitte la page avant que le visiteur touche la bannière, et que deux destinataires manquent dans la liste des fournisseurs. La responsable de la protection des données considère ce constat comme un problème de chaîne de consentement, pas de configuration des balises.

:::

## Où commence l'article 5, paragraphe 3

L'article 5, paragraphe 3 de la directive ePrivacy est le point d'entrée pour les cookies et les technologies similaires. Les États membres doivent garantir que le stockage d'informations ou l'accès à des informations déjà stockées dans l'équipement terminal des abonnés et utilisateurs n'est permis que lorsque la personne a reçu des informations claires et complètes sur les finalités et s'est vu offrir le droit de refuser. La règle comporte aussi une exception étroite pour le stockage ou l'accès qui sert uniquement à l'acheminement d'une communication, ou qui est strictement nécessaire à un service de la société de l'information demandé expressément par l'utilisateur.

La règle porte sur l'équipement, pas seulement sur les données à caractère personnel. Les lignes directrices 2/2023 du Comité européen de la protection des données (CEPD) sur la portée technique de l'article 5, paragraphe 3 confirment que la disposition dépasse les cookies HTTP. Le stockage local, les pixels de suivi, les kits de développement logiciel, les identifiants d'appareil et d'autres moyens de lire ou d'écrire des informations sur un téléphone, un ordinateur portable ou un appareil connecté peuvent tous entrer dans son champ. Cela compte pour un audit de technologies publicitaires : une équipe qui recense seulement les cookies du navigateur manquera le SDK de l'application et le pixel côté serveur.

Lorsque l'information constitue une donnée à caractère personnel, le RGPD s'applique aussi. Le consentement au stockage ou à l'accès non essentiel doit satisfaire l'article 4, paragraphe 11 et l'article 7 : librement donné, spécifique, éclairé et univoque, manifesté par une action affirmative claire, démontrable, et aussi facile à retirer qu'à donner. La bannière est l'interface, pas la base juridique.

## De la bannière à la demande d'enchère : la chaîne de consentement

La publicité programmatique fait circuler des données dans une chaîne d'acteurs. Un éditeur vend de l'espace sur sa page. Une plateforme de gestion du consentement enregistre les choix du visiteur. Une plateforme côté offre prépare l'offre et envoie une demande d'enchère à une place de marché publicitaire. Les plateformes côté demande enchérissent pour le compte d'annonceurs, souvent avec des segments d'audience fournis par des plateformes de gestion des données. Des fournisseurs de mesure comptent les impressions et les conversions. Chaque maillon peut stocker ou lire des informations sur l'équipement, et chaque destinataire qui traite des données à caractère personnel a besoin d'une base juridique et d'une description transparente.

La chaîne se rompt à des endroits prévisibles. La bannière demande le consentement pour les cookies propres à l'éditeur, mais la demande d'enchère part vers une douzaine de fournisseurs que le visiteur n'a jamais vus. Une balise se déclenche avant que la plateforme de consentement renvoie un signal. Un fournisseur apparaît dans le flux d'enchères mais pas dans la liste des fournisseurs affichée dans la bannière. Un retrait met à jour le cookie de l'éditeur mais pas les identifiants déjà partagés avec des partenaires. Le SDK de l'application suit l'identifiant publicitaire alors que la bannière du site est la seule surface de consentement. Un nouveau sous-fournisseur est ajouté à la série sans nouvelle information. Chacun de ces cas transforme une première couche valable en chaîne invalide.

## Le consentement doit nommer l'étendue du partage

Le consentement est spécifique. Il doit couvrir les finalités, les catégories de données et les destinataires ou catégories de destinataires auxquels la personne accepte. Une phrase vague sur des partenaires est faible lorsque les données circulent vers des centaines de sociétés pour le profilage, la mesure et le suivi entre sites. L'article 7, paragraphe 1 ajoute une obligation de documentation : le responsable du traitement doit pouvoir démontrer que la personne a consenti. Une preuve utile comprend la version de la bannière, les finalités et les fournisseurs affichés, l'horodatage, la langue, l'appareil et le choix effectué.

Le retrait fait partie de la même obligation. L'article 7, paragraphe 3 exige que le retrait soit aussi facile que le consentement, et la personne doit être informée de ce droit avant de consentir. Pour les technologies publicitaires, le retrait doit se propager. Si un visiteur retire son consentement le mardi, le signal de consentement envoyé à chaque fournisseur le mercredi doit refléter ce choix, et l'éditeur doit pouvoir montrer quels fournisseurs ont reçu la mise à jour.

## Le ciblage sur les médias sociaux

Les médias sociaux ajoutent une seconde couche de rôles. Un annonceur qui téléverse une liste de clients pour constituer une audience personnalisée est responsable du traitement pour cette liste et pour les critères de ciblage qu'il choisit. La plateforme est responsable du traitement pour son propre système publicitaire et, dans l'analyse des lignes directrices 8/2020 du CEPD sur le ciblage des utilisateurs des médias sociaux, la plateforme et la partie qui cible peuvent être responsables conjoints du traitement pour l'opération de ciblage. La responsabilité conjointe entraîne un arrangement au titre de l'article 26 et de la transparence sur ce que fait chacun.

Le hachage des adresses e-mail avant le téléversement ne change pas le statut juridique de la liste. Un hachage est une pseudonymisation au titre de l'article 4, paragraphe 5 tant que l'annonceur conserve les adresses d'origine et que la plateforme peut associer le hachage à un compte. L'annonceur a toujours besoin d'une base juridique pour le téléversement, doit informer les clients au titre des articles 13 ou 14 et doit vérifier que les critères d'audience ne ciblent pas des catégories particulières de données. Une audience similaire construite à partir de clients ayant acheté un produit de santé peut étendre la portée d'un ciblage lié à la santé au-delà des personnes qui ont consenti.

## Profilage et article 22

Le profilage au titre de l'article 4, paragraphe 4 est un traitement automatisé qui évalue des aspects personnels d'une personne, comme ses centres d'intérêt, son comportement, sa localisation ou ses préférences. Le ciblage publicitaire est généralement du profilage. L'article 22 est plus étroit : il protège une personne contre une décision prise uniquement par des moyens automatisés, profilage compris, qui produit des effets juridiques ou des conséquences similaires significatives pour elle. Construire un segment d'audience n'est pas, en soi, une décision au sens de l'article 22. Les lignes directrices du CEPD sur la prise de décision automatisée et le profilage examinent cette frontière.

La frontière compte lorsque le système commence à décider quelque chose pour la personne plutôt qu'à la décrire. Une décision automatisée qui fixe un prix, refuse une offre, bloque un accès ou classe une personne d'une manière qui détermine un service peut franchir le seuil. L'article 22, paragraphe 2 n'autorise alors la décision que lorsqu'elle est nécessaire à un contrat, autorisée par la loi ou fondée sur un consentement explicite. L'article 22, paragraphe 3 exige des garanties, dont l'intervention humaine, la possibilité d'exprimer son point de vue et une voie pour contester le résultat. L'article 22, paragraphe 4 restreint les décisions fondées sur des catégories particulières de données.

## Points de contrôle dans la chaîne de consentement

Le tableau transforme la chaîne en points de contrôle d'audit. Utilisez-le lorsqu'un client demande où le consentement couvre le flux de données.

| Maillon | Question à poser | Défaillance typique | Contrôle |
|---|---|---|---|
| Inventaire des balises | Qu'est-ce qui lit ou écrit sur l'équipement ? | Seuls les cookies sont listés | Recenser les pixels, SDK, stockage local et identifiants |
| Première couche | L'information est-elle claire et le refus facile ? | Accepter dominant, refuser enfoui | Contrôles accepter et refuser de poids égal, langage clair |
| Liste des fournisseurs | Correspond-elle aux destinataires réels ? | Des enchérisseurs inconnus reçoivent des données | Mettre à jour la liste, bloquer les balises non listées, revoir les contrats |
| Signal de consentement | Les balises attendent-elles un choix valable ? | La balise se déclenche au chargement de la page | Verrou dans le gestionnaire de balises, tests avant consentement |
| Preuve | Pouvez-vous prouver le choix ? | Ni version ni horodatage | Journal de consentement avec portée et version de la bannière |
| Retrait | Atteint-il chaque partenaire ? | Seul le cookie de l'éditeur est effacé | Propager le signal, liste de suppression, tester |
| Téléversement social | La base et l'information sont-elles en place ? | Liste hachée traitée comme anonyme | Base, information, analyse des rôles, revue des critères |

## Séquence d'audit pour Wren News

1. Recenser chaque balise, pixel, SDK et clé de stockage sur le site et dans l'application. Classer chacun comme strictement nécessaire ou non essentiel et consigner qui reçoit les données.
2. Tester la première couche dans un navigateur propre. Confirmer qu'aucune balise non essentielle ne se déclenche avant un choix, y compris les balises chargées par le SDK de l'application.
3. Lire la bannière comme le ferait un visiteur. Vérifier si l'information sur les finalités est claire, si le refus est aussi facile que l'acceptation et si une formulation laisse entendre un consentement par le défilement.
4. Comparer la liste des fournisseurs de la plateforme de consentement avec les destinataires vus dans les demandes d'enchère et les journaux serveur. Ajouter les destinataires manquants ou bloquer leurs balises.
5. Inspecter les preuves de consentement. Confirmer que les finalités, les fournisseurs, la version et l'horodatage sont conservés et que la preuve peut être reliée au signal envoyé en aval.
6. Tester le retrait. Retirer le consentement, puis vérifier que le signal change pour chaque fournisseur et qu'une visite ultérieure ne rétablit pas le suivi par défaut.
7. Revoir les rôles et les contrats. Identifier les relations de responsable du traitement et de responsable conjoint, mettre en place un arrangement au titre de l'article 26 si nécessaire et conserver les conditions de l'article 28 pour les sous-traitants.
8. Vérifier toute décision automatisée qui dépasse la segmentation, comme la tarification ou l'éligibilité automatiques, au regard de l'article 22 et de l'article 35.

## Où la chaîne échoue le plus souvent

:::warning L'intérêt légitime n'est pas une clé du bocal à cookies

Certaines bannières de consentement offrent un interrupteur qui permet au site de s'appuyer sur les intérêts légitimes pour les cookies publicitaires au lieu du consentement. Cet interrupteur ne satisfait pas l'article 5, paragraphe 3 de la directive ePrivacy. La disposition exige une information claire et le droit de refuser le stockage ou l'accès sur l'équipement, et la norme du RGPD en matière de consentement s'applique lorsque le consentement est la voie choisie. L'article 6, paragraphe 1, point f est une base juridique pour traiter les données à caractère personnel une fois la règle sur l'équipement satisfaite ; il ne peut pas remplacer cette règle. Supprimez l'interrupteur ou limitez-le aux traitements qui n'impliquent ni stockage ni accès sur l'équipement terminal.

:::

:::exam-lens Séparer les règles sur l'équipement, les données et les décisions

Cet objectif vous demande de distinguer trois couches. L'article 5, paragraphe 3 de la directive ePrivacy régit l'accès à l'équipement terminal et exige une information et un droit de refus, avec une exception étroite de stricte nécessité. Le RGPD régit les données à caractère personnel qui circulent ensuite : base juridique, transparence, rôles et droits. L'article 22 régit les décisions uniquement automatisées produisant des effets juridiques ou similaires significatifs, catégorie plus étroite que le profilage. Les confusions courantes consistent à limiter l'article 5, paragraphe 3 aux cookies, à traiter un interrupteur d'intérêt légitime comme un consentement valable, à ignorer les SDK et les pixels, à supposer que le consentement de l'éditeur couvre chaque fournisseur en aval et à traiter chaque segment publicitaire comme une décision de l'article 22. Dans un scénario, tracez d'abord le flux de données, puis testez le consentement à chaque maillon.

:::
