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

L'article 5, paragraphe 3 de la directive ePrivacy est le point d'entrée pour les cookies et les technologies similaires. Les États membres doivent garantir que le stockage d'informations ou l'accès à des informations déjà stockées dans l'équipement terminal des abonnés et utilisateurs n'est permis qu'après le consentement de l'abonné ou de l'utilisateur, donné après réception d'informations claires et complètes sur les finalités. Ce consentement n'est pas requis pour un stockage ou un accès servant uniquement à acheminer une communication, ou strictement nécessaire à la fourniture d'un service de la société de l'information explicitement demandé par l'abonné ou l'utilisateur.

La règle porte sur l'équipement, pas seulement sur les données à caractère personnel. Les lignes directrices 2/2023 du Comité européen de la protection des données (CEPD) sur la portée technique de l'article 5, paragraphe 3 confirment que la disposition dépasse les cookies HTTP. Le stockage local, les pixels de suivi, les kits de développement logiciel, les identifiants d'appareil et d'autres moyens de lire ou d'écrire des informations sur un téléphone, un ordinateur portable ou un appareil connecté peuvent tous entrer dans son champ. Cela compte pour un audit de technologies publicitaires : une équipe qui recense seulement les cookies du navigateur manquera le SDK de l'application et les pixels de suivi.

Lorsque l'information constitue une donnée à caractère personnel, le RGPD s'applique aussi. Le consentement au stockage ou à l'accès non essentiel doit satisfaire l'article 4, paragraphe 11 et l'article 7 : librement donné, spécifique, éclairé et univoque, manifesté par une action affirmative claire, démontrable, et aussi facile à retirer qu'à donner. La bannière est l'interface, pas la base juridique.

## De la bannière à la demande d'enchère : la chaîne de consentement

La publicité programmatique fait circuler des données dans une chaîne d'acteurs. Un éditeur vend de l'espace sur sa page. Une plateforme de gestion du consentement enregistre les choix du visiteur. Une plateforme côté offre prépare l'offre et envoie une demande d'enchère à une place de marché publicitaire. Les plateformes côté demande enchérissent pour le compte d'annonceurs, souvent avec des segments d'audience fournis par des plateformes de gestion des données. Des fournisseurs de mesure comptent les impressions et les conversions. Chaque maillon peut stocker ou lire des informations sur l'équipement, et chaque destinataire qui traite des données à caractère personnel a besoin d'une base juridique et d'une description transparente.

Wren a repéré deux destinataires absents de la liste et une demande d'enchère prématurée. Remontez de l'identifiant à sa lecture sur le terminal. Vérifiez que le navigateur ne disposait d'aucune autorisation préalable. Si la balise publicitaire lit le cookie dès cette première visite, bloquez-la avant l'enchère suivante. Faire défiler la page et poursuivre sa lecture ne vaut pas consentement.

## Le consentement doit nommer l'étendue du partage

Nommez chaque responsable du traitement qui invoque le même consentement. Indiquez les données concernées et proposez un choix séparé par finalité distincte. La mention générique de partenaires laisse le visiteur dans le doute sur les auteurs du profilage. Pour l'article 7(1), conservez la preuve du choix, de l'heure, de la version de la bannière, des finalités et des responsables présentés. Limitez les identifiants dans le journal.

Le retrait fait partie de la même obligation. L'article 7, paragraphe 3 exige que le retrait soit aussi facile que le consentement, et la personne doit être informée de ce droit avant de consentir. Pour les technologies publicitaires, le retrait doit se propager. Si un visiteur retire son consentement le mardi, le signal de consentement envoyé à chaque fournisseur le mercredi doit refléter ce choix, et l'éditeur doit pouvoir montrer quels fournisseurs ont reçu la mise à jour.

## Le ciblage sur les médias sociaux

Les médias sociaux ajoutent une seconde couche de rôles. Un annonceur qui téléverse une liste de clients pour constituer une audience personnalisée est responsable du traitement pour cette liste et pour les critères de ciblage qu'il choisit. La plateforme est responsable du traitement pour son propre système publicitaire et, dans l'analyse des lignes directrices 8/2020 du CEPD sur le ciblage des utilisateurs des médias sociaux, la plateforme et la partie qui cible peuvent être responsables conjoints du traitement pour l'opération de ciblage. La responsabilité conjointe entraîne un arrangement au titre de l'article 26 et de la transparence sur ce que fait chacun.

La plateforme peut rapprocher les adresses hachées des comptes. La liste reste donc constituée de données personnelles. La pseudonymisation au sens de l'article 4(5) exige aussi de séparer et de protéger les informations supplémentaires. Vérifiez la base du transfert et l'information selon les articles 13 ou 14. Si un segment révèle des données de santé, il faut aussi une exception de l'article 9. Les clients existants ne peuvent consentir au nom des personnes d'une audience similaire.

## Profilage et article 22

Le profilage au titre de l'article 4, paragraphe 4 est un traitement automatisé qui évalue des aspects personnels d'une personne, comme ses centres d'intérêt, son comportement, sa localisation ou ses préférences. Le ciblage publicitaire est généralement du profilage. L'article 22 est plus étroit : il protège une personne contre une décision prise uniquement par des moyens automatisés, profilage compris, qui produit des effets juridiques ou des conséquences similaires significatives pour elle. Construire un segment d'audience n'est pas, en soi, une décision au sens de l'article 22. Les lignes directrices du CEPD sur la prise de décision automatisée et le profilage examinent cette frontière.

Le refus automatique d'accès à un service essentiel peut franchir ce seuil. En cas de nécessité contractuelle ou de consentement explicite, l'article 22(3) garantit notamment le droit d'obtenir une intervention humaine, d'exprimer son point de vue et de contester la décision. Si le droit de l'Union ou d'un État membre autorise la décision, il doit prévoir des garanties selon l'article 22(2)(b). L'article 22(4) encadre davantage les décisions fondées sur des catégories particulières.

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
2. Testez séparément un nouveau profil de navigateur et une nouvelle installation de l'application. Vérifiez que les cookies publicitaires et le suivi par SDK restent désactivés avant consentement et après refus.
3. Lire la bannière comme le ferait un visiteur. Vérifier si l'information sur les finalités est claire, si le refus est aussi facile que l'acceptation et si une formulation laisse entendre un consentement par le défilement.
4. Bloquez les deux destinataires absents de la liste. Avant toute reprise, vérifiez les rôles, les informations, les bases juridiques et le renouvellement du consentement lorsque le choix initial est insuffisant.
5. Inspecter les preuves de consentement. Confirmer que les finalités, les fournisseurs, la version et l'horodatage sont conservés et que la preuve peut être reliée au signal envoyé en aval.
6. Tester le retrait. Retirer le consentement, puis vérifier que le signal change pour chaque fournisseur et qu'une visite ultérieure ne rétablit pas le suivi par défaut.
7. Revoir les rôles et les contrats. Identifier les relations de responsable du traitement et de responsable conjoint, mettre en place un arrangement au titre de l'article 26 si nécessaire et conserver les conditions de l'article 28 pour les sous-traitants.
8. Vérifier toute décision automatisée qui dépasse la segmentation, comme la tarification ou l'éligibilité automatiques, au regard de l'article 22 et de l'article 35.

## Où la chaîne échoue le plus souvent

:::warning Cookies publicitaires avant consentement

Certaines bannières de consentement offrent un interrupteur permettant au site de se fonder sur l’intérêt légitime pour les cookies publicitaires plutôt que sur le consentement. Cet interrupteur ne peut pas remplacer le consentement exigé par l’article 5, paragraphe 3 de la directive ePrivacy. Cette disposition exige le consentement après une information claire et complète sur les finalités, sous réserve des exceptions étroites relatives à l’acheminement d’une communication et au service strictement nécessaire. Le standard du RGPD s’applique lorsque le consentement est la voie retenue. L’article 6, paragraphe 1, point f, peut fournir une base juridique au traitement ultérieur des données à caractère personnel si ses conditions sont réunies, mais il ne remplace pas le consentement requis pour l’équipement terminal. Supprimez cet interrupteur ou limitez-le aux traitements qui n’impliquent ni stockage ni accès sur l’équipement terminal.

:::

:::exam-lens Séparer les règles sur l'équipement, les données et les décisions

Cet objectif vous demande de distinguer trois couches. L'article 5, paragraphe 3 de la directive ePrivacy régit l'accès à l'équipement terminal et exige un consentement préalable après une information claire et complète sur les finalités, sous réserve des exceptions étroites relatives à l'acheminement d'une communication et au service strictement nécessaire explicitement demandé par l'utilisateur. Le RGPD régit les données à caractère personnel qui circulent ensuite : base juridique, transparence, rôles et droits. L'article 22 régit les décisions uniquement automatisées produisant des effets juridiques ou similaires significatifs, catégorie plus étroite que le profilage. Les confusions courantes consistent à limiter l'article 5, paragraphe 3 aux cookies, à traiter un interrupteur d'intérêt légitime comme un consentement valable, à ignorer les SDK et les pixels, à supposer que le consentement de l'éditeur couvre chaque fournisseur en aval et à traiter chaque segment publicitaire comme une décision de l'article 22. Dans un scénario, tracez d'abord le flux de données, puis vérifiez le consentement à chaque maillon.

:::
