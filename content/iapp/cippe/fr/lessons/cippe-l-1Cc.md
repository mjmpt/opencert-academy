---
id: cippe-l-1Cc
exam: cippe
lang: fr
title: "La conception du RGPD : principes, structure et objectifs"
summary: "Lit le RGPD comme un système : les principes de l’article 5, la structure par chapitres, le lien entre principes, bases juridiques, droits et responsabilité, et les objectifs d’harmonisation et de droits renforcés."
review:
  expert: { by: "Hermes French technical review AI", date: "2027-01-01" }
  second: { by: "Hermes French editorial review AI", date: "2027-01-01" }
status: published
---

:::brief Briefing du conseil d’Orchard Energy

Orchard Energy installe des compteurs intelligents dans 400 000 foyers. Après une visite d’une autorité de contrôle, le nouveau délégué à la protection des données doit expliquer le RGPD à l’équipe de direction en une heure. Le directeur des opérations veut savoir pourquoi le règlement comporte des principes, des bases juridiques, des droits et des règles de responsabilité plutôt qu’une simple liste de contrôle. Le responsable du service client demande si le consentement est requis pour tout. Le directeur financier veut savoir où se situent les amendes dans la structure. Le DPO ouvre le règlement et dessine d’abord la colonne vertébrale.

:::

## Un règlement avec une colonne vertébrale

Le RGPD est un règlement, pas une directive. La leçon 1B donne ses dates d’adoption et d’application et explique la voie des traités. Il est obligatoire dans tous ses éléments et directement applicable dans chaque État membre. Cela signifie que le même texte gouverne un responsable du traitement à Lisbonne, un sous-traitant à Varsovie et un organisme public à Helsinki, sous réserve des domaines où le règlement laisse aux États membres une marge pour préciser les règles.

Le règlement est aussi un système. Ses articles sont disposés dans un ordre délibéré : dispositions générales, principes, droits, obligations du responsable du traitement et du sous-traitant, transferts, autorités de contrôle, coopération, recours et sanctions, situations spécifiques, actes d’exécution et dispositions finales. Les principes fixent la norme. Les bases juridiques autorisent le traitement. Les droits donnent aux personnes un moyen de faire respecter la norme. Les règles de responsabilité exigent du responsable du traitement qu’il expose son raisonnement. Le chapitre d’application donne aux autorités de contrôle les outils pour réagir.

L’article 1 énonce les deux objectifs : la protection des personnes physiques à l’égard du traitement et la libre circulation des données à caractère personnel au sein de l’Union. Les deux objectifs sont censés fonctionner ensemble, pas s’annuler.

## Les sept principes et la clause de responsabilité

L’article 5 est la colonne vertébrale. Les lignes directrices de la Commission européenne énumèrent sept principes clés, et l’article ajoute un deuxième paragraphe qui rend le responsable du traitement redevable de la démonstration de la conformité.

| Principe | Libellé de l’article 5 | Test pratique |
|---|---|---|
| Licéité, loyauté et transparence | Traité de manière licite, loyale et transparente | Pouvez-vous expliquer la base et la finalité à la personne en langage clair ? |
| Limitation des finalités | Collectées pour des finalités déterminées, explicites et légitimes | La personne reconnaîtrait-elle le nouvel usage comme compatible avec la finalité initiale ? |
| Minimisation des données | Adéquates, pertinentes et limitées à ce qui est nécessaire | Pouvez-vous supprimer chaque champ sans casser le service ? |
| Exactitude | Exactes et, si nécessaire, tenues à jour | Existe-t-il une voie pour corriger un enregistrement erroné ? |
| Limitation de la conservation | Conservées sous une forme permettant l’identification pendant une durée n’excédant pas celle nécessaire | Le calendrier de conservation correspond-il à la finalité, et non à la taille des sauvegardes ? |
| Intégrité et confidentialité | Traitées avec une sécurité appropriée | L’accès, le chiffrement, la journalisation et les tests sont-ils proportionnés au risque ? |
| Responsabilité | Le responsable du traitement doit démontrer la conformité | Pouvez-vous produire le registre, l’analyse et la décision ? |

Le résumé de la Commission utilise la même liste. L’effet pratique est que chaque ligne du tableau devient une question qu’un superviseur peut poser, et chaque question a besoin d’une réponse dans le dossier.

Deux aspects de l’article 5 sont faciles à manquer. La loyauté est une obligation distincte : une opération de traitement peut avoir une base juridique valable et rester déloyale, par exemple si elle utilise les données d’une manière qui surprend la personne ou désavantage un groupe vulnérable sans justification. La clause de responsabilité de l’article 5, paragraphe 2, n’est pas non plus un exercice de documentation ajouté à la fin. Elle façonne toute la conception : le responsable du traitement doit pouvoir montrer comment il a respecté les principes.

## Les chapitres dans l’ordre

Une carte du règlement vous aide à trouver la règle dont vous avez besoin. Les intitulés des chapitres et les plages d’articles sont stables dans le texte.

| Chapitre | Articles | Objet |
|---|---|---|
| I | 1 à 4 | Dispositions générales et définitions |
| II | 5 à 11 | Principes |
| III | 12 à 23 | Droits de la personne concernée |
| IV | 24 à 43 | Responsable du traitement et sous-traitant |
| V | 44 à 50 | Transferts vers des pays tiers et des organisations internationales |
| VI | 51 à 59 | Autorités de contrôle indépendantes |
| VII | 60 à 76 | Coopération et cohérence |
| VIII | 77 à 84 | Recours, responsabilité et sanctions |
| IX | 85 à 91 | Dispositions relatives à des situations de traitement particulières |
| X | 92 à 93 | Actes délégués et actes d’exécution |
| XI | 94 à 99 | Dispositions finales |

L’ordre est un ordre de lecture. Commencez par les définitions de l’article 4, vérifiez le champ d’application aux articles 2 et 3, appliquez l’article 5, trouvez une base juridique à l’article 6 et une condition de l’article 9 si nécessaire, puis vérifiez les droits, les obligations du responsable du traitement, les transferts et l’application. Cet ordre évite l’erreur courante de sauter à une base juridique avant de vérifier le champ d’application.

## Principes, bases et droits : une chaîne travaillée

Orchard Energy veut lancer une fonction d’aperçus de l’énergie du foyer. La fonction utilise des relevés de compteur toutes les demi-heures, le code postal, la taille du ménage et l’historique de paiement pour envoyer un score d’efficacité hebdomadaire et proposer une mise à niveau de tarif. Déroulez la chaîne.

1. Champ d’application et définitions. Les relevés de compteur et le code postal concernent un foyer identifié ou identifiable, donc les données sont des données à caractère personnel au sens de l’article 4, paragraphe 1. La fonction est un traitement au sens de l’article 4, paragraphe 2. Le RGPD s’applique.
2. Finalité. La finalité est de fournir la fonction d’aperçus et de proposer un tarif. Écrivez-la en termes spécifiques. Une finalité vague comme « améliorer l’expérience client » ne soutiendra pas un projet d’analyse ultérieur.
3. Minimisation. Le score a-t-il besoin de l’historique de paiement ? A-t-il besoin du code postal complet ? Si la fonction marche avec un secteur de code postal et sans données de paiement, abandonnez les champs superflus. Le test est la nécessité, pas l’utilité.
4. Base juridique. La fonction fait partie du service auquel le client a souscrit, ce qui peut renvoyer au contrat au titre de l’article 6, paragraphe 1, point b). La mise à niveau de tarif est de la prospection directe, ce qui peut renvoyer au consentement ou aux intérêts légitimes selon le canal et les règles nationales ePrivacy. La base doit être choisie par finalité.
5. Vérification des catégories particulières. La consommation d’énergie peut révéler la santé, la religion ou la composition du ménage dans certains cas. Si la fonction déduit une condition de santé des schémas de consommation, l’article 9 est engagé et une condition de l’article 9, paragraphe 2, est nécessaire. Sinon, le risque d’inférence a encore besoin d’un examen de loyauté.
6. Droits et transparence. Le client a un droit d’accès aux relevés et au score, un droit de rectification si les données sont fausses, un droit à la portabilité des données fournies par la personne lorsque le traitement est automatisé et fondé sur le consentement ou le contrat, et un droit d’opposition au traitement fondé sur les intérêts légitimes et à la prospection directe. La déclaration de confidentialité doit expliquer les finalités, la base, les destinataires, la durée de conservation et les droits.
7. Responsabilité. Consignez la finalité, la base, la décision de minimisation, la durée de conservation et le test de mise en balance. Si la fonction utilise une nouvelle technologie et est susceptible d’entraîner un risque élevé, réalisez une analyse d’impact relative à la protection des données au titre de l’article 35 avant le lancement.

La chaîne montre pourquoi le RGPD n’est pas une simple liste de contrôle. Chaque étape pose une question différente et produit un dossier différent. La base juridique ne répond pas à la question de la minimisation. La déclaration de confidentialité ne corrige pas une conception déloyale. L’analyse d’impact ne remplace pas la base.

## Les couches fondées sur le risque et la responsabilité

Le RGPD est souvent décrit comme fondé sur le risque. Cela ne signifie pas que les principes sont facultatifs lorsque le risque est faible. Cela signifie que les obligations sont calibrées sur le risque. L’article 24 exige des mesures techniques et organisationnelles appropriées qui tiennent compte de la nature, de la portée, du contexte et des finalités du traitement, ainsi que de la probabilité et de la gravité variables des risques pour les droits et libertés des personnes physiques. L’article 25 exige la protection des données dès la conception et par défaut. L’article 32 exige des mesures de sécurité adaptées au risque. L’article 35 exige une analyse d’impact avant un traitement susceptible d’entraîner un risque élevé, en particulier lorsque des nouvelles technologies sont utilisées.

La couche de responsabilité est la preuve. L’article 5, paragraphe 2, rend le responsable du traitement redevable de la démonstration de la conformité. L’article 24 exige des mesures qui garantissent et permettent au responsable du traitement de prouver que le traitement respecte le règlement. L’article 30 exige des registres des activités de traitement. L’article 37 exige un délégué à la protection des données dans des cas définis, notamment lorsque les activités principales impliquent une surveillance régulière, systématique et à grande échelle des personnes concernées, ou un traitement à grande échelle de catégories particulières. Les registres, les analyses, les politiques et les contrats sont la manière dont le responsable du traitement expose son raisonnement à un superviseur, à un tribunal ou à un client.

## Les objectifs : harmonisation et droits renforcés

Le résumé de la Commission plaide pour un règlement unique : une conformité plus simple pour les entreprises et les organismes publics dans le marché unique, et moins de fragmentation entre les systèmes nationaux. La leçon 1C a exposé la divergence qui a suivi la transposition nationale de la directive de 1995.

L’objectif d’harmonisation explique le choix d’un règlement plutôt que d’une directive. Comme la leçon 1C l’a montré, la transposition a produit des règles divergentes. Un règlement s’applique directement, donc le socle est le même. L’harmonisation n’est pas totale : le RGPD permet aux États membres de préciser des règles dans des domaines tels que l’emploi, la santé, la recherche et la liberté d’expression, mais le cadre central est commun.

L’objectif de droits explique le renforcement de la position de la personne concernée. Le règlement rend plus explicites et plus forts des droits que la directive 95/46/CE abordait déjà, comme le droit d’opposition et les règles sur les décisions entièrement automatisées. Il ajoute un nouveau droit à la portabilité des données. Il ajoute la responsabilité et l’analyse d’impact, et il renforce les autorités de contrôle par le mécanisme de cohérence et le Comité européen de la protection des données.

L’application ferme la boucle. Une autorité de contrôle peut enquêter et émettre des avertissements, des réprimandes, des injonctions et des amendes au titre de l’article 58. Une personne concernée peut introduire une réclamation au titre de l’article 77, exercer un recours juridictionnel au titre de l’article 79 et demander une indemnisation au titre de l’article 82. Les amendes comportent deux niveaux principaux : jusqu’à 10 millions d’euros ou 2 pour cent du chiffre d’affaires mondial, et jusqu’à 20 millions d’euros ou 4 pour cent pour les principes de base, les bases juridiques, les droits et les transferts, le montant le plus élevé étant retenu.

:::predict Un chef de produit demande si une fonction peut s’appuyer sur les intérêts légitimes parce que la déclaration de confidentialité divulgue le traitement et que le client peut se désinscrire. Est-ce suffisant ?

Non. La divulgation et la possibilité de refus aident pour la transparence et le droit d’opposition, mais elles ne rendent pas licite une conception déloyale ou inutile. Le responsable du traitement a encore besoin d’une base juridique valable, d’une finalité déterminée et compatible, d’une minimisation des données, d’un dossier exact et d’une sécurité appropriée. Si la fonction implique une nouvelle technologie et un risque élevé, une analyse d’impact peut aussi être requise avant le lancement. La déclaration est un contrôle dans le système, pas un substitut au reste.

:::

## Lire le RGPD comme un seul système

:::exam-lens Séparer principes, bases, droits et responsabilité

Cet objectif vous demande de lire le RGPD comme une structure intégrée plutôt que comme une liste de règles. Appliquez cette structure à la décision : les principes régissent la manière de traiter, une base juridique explique pourquoi le traitement est permis, les droits précisent ce qu’une personne peut demander et la responsabilité porte sur ce que le responsable doit démontrer. Les confusions courantes consistent à traiter le consentement comme la base par défaut de tout traitement, à traiter la responsabilité comme une simple tâche de documentation, à supposer que l’approche fondée sur le risque rend les principes facultatifs et à penser que la Charte ou la directive ePrivacy fait partie du RGPD. Une vérification utile : un principe décrit comment le traitement doit être fait ; une base juridique décrit pourquoi il est autorisé ; un droit décrit ce que la personne peut exiger ; la responsabilité décrit ce que le responsable du traitement doit pouvoir montrer.

:::
