---
id: saa-l-1.2b
exam: saa-c03
lang: fr
title: "Protection des applications en périphérie: WAF, Shield, CloudFront, Cognito et sécurité des API"
summary: "Défendez les applications publiques contre les attaques DDoS et Web et contrôlez l'accès des utilisateurs avec AWS WAF, AWS Shield, CloudFront, Amazon Cognito et les mécanismes d'autorisation API Gateway."
---

## Scénario

Un vendeur de billets en ligne ouvre la vente pour un concert populaire. Lors de la dernière mise en vente, des bots ont martelé la page de connexion, une tentative d'injection SQL a ciblé le point de terminaison de recherche et une attaque volumétrique a brièvement ralenti le site. L'application mobile stocke également les mots de passe des utilisateurs dans sa propre base de données, ce que l'équipe de sécurité souhaite arrêter. On vous demande de protéger la périphérie de l'application et de déplacer la connexion des utilisateurs vers un service géré.

## Ce qu'il faut savoir

### Vecteurs de menace en dehors d'AWS

Le guide d'examen mentionne des menaces telles que DDoS et l'injection SQL. Elles correspondent aux couches du modèle OSI, et AWS propose un service pour chaque couche.

| Menace | Couche | Défense typique |
|---|---|---|
| Inondation SYN, réflexion UDP, DDoS volumétrique | 3 et 4 | AWS Shield, CloudFront, Route 53, Global Accelerator |
| Inondation HTTP, trafic de bots | 7 | Règles basées sur le débit AWS WAF, Bot Control, CloudFront |
| Injection SQL, script intersite (XSS) | 7 | Groupes de règles gérées AWS WAF |
| Bourrage d'identifiants, piratage de compte | 7 | Prévention contre le piratage de compte WAF, Cognito, MFA |
| Origine exposée | Réseau | Restreindre l'origine à CloudFront, groupes de sécurité, sous-réseaux privés |

### AWS Shield

**Shield Standard** est activé automatiquement pour tous les clients AWS sans frais supplémentaires et protège contre les attaques courantes au niveau réseau et transport (couches 3 et 4). **Shield Advanced** est un abonnement payant qui ajoute la protection de ressources spécifiques (distributions CloudFront, zones hébergées Route 53, accélérateurs Global Accelerator, Elastic Load Balancers, adresses Elastic IP), la détection et l'atténuation d'attaques plus importantes, l'accès à la Shield Response Team, la protection financière contre les frais de mise à l'échelle causés par les attaques et une visibilité quasi en temps réel des attaques. À l'examen, Shield Standard est la réponse par défaut pour "protection de base incluse", et Shield Advanced est la réponse lorsque la question mentionne l'équipe d'intervention, la protection des coûts ou les diagnostics d'attaque avancés.

### AWS WAF

AWS WAF est un pare-feu d'application Web qui inspecte les requêtes HTTP et HTTPS. Vous attachez une **ACL Web** (web ACL) à une ressource prise en charge: distribution CloudFront, Application Load Balancer, API REST API Gateway, API AppSync, groupe d'utilisateurs Cognito ou service App Runner. Une ACL Web contient des règles et des groupes de règles, chacun doté d'une action: Allow, Block, Count ou CAPTCHA/Challenge. Types de règles:

- **Groupes de règles gérées** d'AWS (jeu de règles de base, base de données SQL, entrées malveillantes connues, réputation IP) ou de vendeurs de la Place de marché. Ils constituent le moyen rapide de couvrir l'injection SQL et le script intersite.
- **Règles basées sur le débit** (rate-based rules) qui comptent les requêtes provenant d'une IP (ou d'une autre clé d'agrégation) dans une fenêtre temporelle et bloquent lorsque la limite est dépassée. Elles arrêtent les inondations HTTP simples et la force brute.
- **Règles personnalisées** qui correspondent sur des jeux d'IP, la géographie, les en-têtes, le corps, les chaînes de requête et les expressions régulières.

WAF est régional pour ALB, API Gateway et d'autres services, et mondial lorsqu'il protège CloudFront. Démarrez les nouvelles règles en mode Count, observez les journaux, puis passez à Block.

### CloudFront comme couche de sécurité

Diffuser le trafic via Amazon CloudFront masque l'origine et absorbe les attaques volumétriques en périphérie. Utilisez HTTPS entre les spectateurs et CloudFront, ainsi qu'entre CloudFront et l'origine. Pour une origine S3, utilisez le **contrôle d'accès à l'origine (OAC)** afin que le compartiment n'accepte les requêtes que depuis la distribution et que le compartiment lui-même reste privé. Pour une origine personnalisée telle qu'un ALB, ajoutez un en-tête secret vérifié par l'origine, ou restreignez le groupe de sécurité de l'ALB à la liste de préfixes gérée de CloudFront. Les URL signées et les cookies signés restreignent l'accès aux contenus payants ou privés. Les restrictions géographiques bloquent ou autorisent des pays.

### Amazon Cognito

Cognito gère la connexion pour les clients de votre application. Il comporte deux parties:

- Les **groupes d'utilisateurs** (user pools) sont des répertoires d'utilisateurs. Ils gèrent l'inscription, la connexion, les politiques de mot de passe, la MFA, la récupération de compte, la fédération sociale et SAML ou OIDC, et délivrent des jetons Web JSON (jetons ID, d'accès et d'actualisation).
- Les **groupes d'identités** (identity pools) échangent un jeton d'un groupe d'utilisateurs, d'un fournisseur social ou d'un autre fournisseur d'identité contre des informations d'identification AWS temporaires, afin qu'une application mobile puisse appeler S3 ou DynamoDB directement avec des permissions délimitées. Les groupes d'identités prennent également en charge les invités non authentifiés avec des rôles restreints.

Une API REST API Gateway peut utiliser un **mécanisme d'autorisation Cognito** (Cognito authorizer) qui valide les jetons du groupe d'utilisateurs sans code. Un **mécanisme d'autorisation Lambda** (Lambda authorizer) exécute une logique personnalisée pour les jetons provenant d'autres systèmes. L'autorisation IAM (SigV4) convient aux appels de service à service. Les clés API et les plans d'utilisation servent à la mesure et à la limitation de débit, et ne constituent pas un mécanisme d'authentification.

### Autres protections pour les applications

Utilisez **AWS Firewall Manager** pour déployer WAF, Shield Advanced et les politiques de groupes de sécurité entre les comptes d'une organisation. **AWS Network Firewall** ajoute une inspection avec état et un filtrage de domaine à l'intérieur d'un VPC. **ACM** fournit les certificats TLS. **Amazon Route 53** est résilient aux attaques de la couche DNS et prend en charge les enregistrements alias pour les points de terminaison protégés.

## Comment cela fonctionne en pratique

Étapes pour durcir le site de billetterie:

1. Placez une distribution CloudFront devant l'ALB. Faites pointer le DNS (un enregistrement alias) vers la distribution.
2. Rendez l'ALB joignable uniquement depuis CloudFront: autorisez la liste de préfixes gérée de CloudFront dans son groupe de sécurité et ajoutez une vérification d'en-tête personnalisé.
3. Créez une ACL Web mondiale attachée à la distribution avec le jeu de règles de base géré par AWS, le groupe de règles de base de données SQL et la liste de réputation IP.
4. Ajoutez une règle basée sur le débit limitant chaque IP à 500 requêtes en cinq minutes sur le chemin `/login`. Utilisez Count d'abord et examinez les échantillons de requêtes.
5. Activez la journalisation WAF vers Amazon Data Firehose ou S3 et examinez les requêtes bloquées.
6. Déplacez la connexion vers un groupe d'utilisateurs Cognito avec la MFA activée. Ajoutez un mécanisme d'autorisation Cognito aux routes API Gateway.
7. Abonnez les ressources critiques à Shield Advanced si l'entreprise a besoin de l'équipe d'intervention et de la protection des coûts.

Un fragment d'une règle basée sur le débit en JSON WAFv2:

```json
{
  "Name": "LoginRateLimit",
  "Priority": 1,
  "Action": { "Block": {} },
  "Statement": {
    "RateBasedStatement": {
      "Limit": 500,
      "AggregateKeyType": "IP",
      "ScopeDownStatement": {
        "ByteMatchStatement": {
          "SearchString": "/login",
          "FieldToMatch": { "UriPath": {} },
          "TextTransformations": [{ "Priority": 0, "Type": "NONE" }],
          "PositionalConstraint": "STARTS_WITH"
        }
      }
    }
  },
  "VisibilityConfig": { "SampledRequestsEnabled": true, "CloudWatchMetricsEnabled": true, "MetricName": "LoginRateLimit" }
}
```

## Pièges courants

- **Attendre d'un groupe de sécurité qu'il bloque l'injection SQL.** Les groupes de sécurité fonctionnent aux couches 3 et 4. Utilisez WAF pour les charges utiles applicatives.
- **Laisser l'origine publique.** Si des attaquants trouvent l'adresse de l'ALB ou du compartiment, ils contournent CloudFront et WAF. Verrouillez l'origine.
- **Bloquer avant de tester.** Une nouvelle règle en mode Block peut couper des utilisateurs légitimes. Exécutez-la d'abord en mode Count.
- **Confondre groupes d'utilisateurs et groupes d'identités.** Les groupes d'utilisateurs authentifient. Les groupes d'identités autorisent avec des informations d'identification AWS.
- **Traiter les clés API comme une sécurité.** Elles identifient les clients pour la limitation de débit. Utilisez des mécanismes d'autorisation pour le contrôle d'accès.
- **Ignorer la règle de région des ACL Web.** Une ACL Web pour CloudFront est créée dans la portée mondiale, une ACL pour un ALB dans la même Région que l'ALB.

## Points clés de l'examen

- Associez la menace (DDoS, injection, bots) à Shield, WAF, CloudFront ou à la limitation de débit.
- Distinguez Shield Standard de Shield Advanced.
- Choisissez les groupes d'utilisateurs Cognito pour la connexion et les groupes d'identités pour les informations d'identification AWS temporaires.
- Choisissez la bonne méthode d'autorisation d'API pour les utilisateurs, les jetons personnalisés et les services.
- Protégez les origines avec OAC ou des listes de préfixes afin que la périphérie ne puisse pas être contournée.

## Résumé

- Shield Standard est automatique. Shield Advanced ajoute l'équipe d'intervention, la protection des coûts et une détection plus riche.
- WAF filtre la couche 7 avec des règles gérées, des règles basées sur le débit et des règles personnalisées sur une ACL Web.
- CloudFront absorbe le trafic et masque les origines, et OAC garde S3 privé.
- Les groupes d'utilisateurs Cognito gèrent la connexion des clients. Les groupes d'identités fournissent des informations d'identification AWS temporaires.
- API Gateway propose des mécanismes d'autorisation Cognito, Lambda et IAM.
- Firewall Manager applique les protections à l'échelle de l'organisation.
