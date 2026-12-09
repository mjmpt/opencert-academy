---
id: ccst-l-6.1
exam: ccst-net
lang: fr
title: "Fonctionnement du filtrage de trafic par les pare-feu"
summary: "Décrire comment les pare-feu filtrent le trafic à l'aide des règles deny et permit, des ports et protocoles bloqués, et de l'inspection avec état (stateful)."
---

## Scénario

Une succursale parvient à consulter des sites fournisseurs et à recevoir ses e-mails, mais un technicien ne peut pas ouvrir le partage du serveur de fichiers et un scan depuis Internet signale un hôte silencieux. Un seul pare-feu explique ces trois comportements par des listes d'autorisations et de refus appliquées aux adresses, ports et protocoles. Les pare-feu sont des moteurs de politique placés sur les chemins réseau. Comprendre l'ordre des règles, la gestion avec état du trafic retour et les ports couramment bloqués transforme une connectivité partielle mystérieuse en une discussion claire sur les règles. Le personnel de premier niveau rédige rarement des règles de production, mais chaque ticket exige des preuves pare-feu recueillies proprement.

## Ce qu'il faut savoir

### Règles, ordre et posture par défaut

Un pare-feu évalue les paquets ou les flux par rapport à une liste ordonnée de règles. Chaque règle vérifie des critères tels que les adresses source et destination, les ports, les protocoles, les applications, les plages horaires et l'identité utilisateur sur les plateformes modernes. La première règle correspondante décide d'autoriser (`permit`) ou de refuser (`deny`), sauf si des règles de journalisation ultérieures s'appliquent également. Un refus implicite (`implicit deny`) à la fin rejette tout ce qui ne correspond à aucune règle. Des règles de refus explicites placées avant des autorisations peuvent masquer les permissions prévues, une erreur de configuration classique où un refus large l'emporte silencieusement sur une autorisation ciblée écrite plus bas.

La conception des règles suit le principe du moindre privilège. N'autorisez que les flux requis entre zones nommées pour des services nommés. Journalisez les refus en périphérie pendant les incidents. Passez les règles en revue pour supprimer les objets inutilisés et les autorisations `any to any` accumulées lors d'urgences. Les dossiers de changement précisent l'objectif métier, le propriétaire et l'expiration des ouvertures temporaires. Les règles masquées, les objets qui se chevauchent et les autorisations de test oubliées sont des classiques d'audit. Les preuves de niveau débutant incluent les numéros de règles lorsqu'un administrateur pare-feu les demande, jamais des ports devinés présentés comme des faits.

Les zones décrivent des niveaux de confiance. Les interfaces tournées vers Internet se trouvent dans des zones non fiables. Les LAN utilisateurs se trouvent dans des zones internes. Les segments de serveurs se trouvent dans des zones protégées avec des autorisations plus restreintes. Les réseaux d'administration se trouvent encore à part. Un paquet qui traverse des zones rencontre la politique. Un paquet qui reste à l'intérieur d'une même zone sur un même commutateur ne traverse aucun pare-feu. Mettre en cause le pare-feu exige donc de connaître le chemin réel. Le trafic intra-VLAN qui ne franchit jamais une frontière routée ne peut pas relever d'une décision de pare-feu.

### Ports, protocoles et trafic retour avec état

Les ports de transport désignent des services. Bloquer le port TCP 25 sortant empêche l'envoi direct de courriels depuis les postes de travail alors que le trafic navigateur sur le port 443 passe. Bloquer le port TCP 3389 entrant stoppe les tentatives RDP depuis Internet alors que le RDP transporté dans un tunnel VPN fonctionne. Les blocages de protocoles vont au-delà des ports. Les numéros de protocole IPsec, les types ICMP et le trafic encapsulé ESP ou AH nécessitent chacun une prise en charge explicite dans les conceptions plus anciennes. Les VPN basés sur UDP et les flux multimédias vocaux souffrent lorsque seules des habitudes TCP façonnent le jeu de règles.

Les pare-feu avec état (stateful) suivent les conversations. Une requête sortante autorisée crée une entrée d'état qui admet les paquets de réponse correspondant au flux, même si aucune règle entrante n'ouvre le serveur. Les paquets entrants non sollicités sans état actif rencontrent le refus implicite et disparaissent. L'état NAT cohabite souvent avec l'état pare-feu sur les équipements de bordure. Le comportement avec état explique les illusions de sécurité sur les réseaux domestiques ainsi que le besoin de redirection de port ou de VPN pour les services entrants. Les filtres de paquets sans état acheminent chaque paquet uniquement selon ses propres en-têtes et peinent à gérer la politique du trafic de retour.

Les pare-feu applicatifs et les plateformes de nouvelle génération inspectent plus profondément les charges utiles, les identités et les signaux de menace. Ils peuvent n'autoriser le port 443 que pour des catégories web approuvées, appliquer des signatures de prévention d'intrusion et journaliser l'identité utilisateur issue de l'intégration à l'annuaire. Cette profondeur accroît la puissance de la politique mais aussi le risque de faux positifs. L'interprétation au niveau débutant commence toujours par les adresses, les ports, la direction et l'ordre des règles avant les verdicts applicatifs. La plupart des incidents de connectivité partielle se résolvent à cette première couche.

### Lire les preuves de blocage sans superstition

Les symptômes se distinguent par service. Lorsqu'une seule application échoue alors que les autres passent, cela suggère une politique de port ou de protocole. Lorsque tout ce qui est distant échoue alors que le trafic local fonctionne, cela suggère une politique de passerelle, de tunnel ou de chemin amont. Un échec de résolution de nom accompagné d'un succès par adresse suggère une politique sur le port DNS ou le résolveur. Un silence au ping alors que les services fonctionnent suggère un filtrage ICMP volontaire. Chaque motif oriente le ticket vers l'administrateur pare-feu avec les tuples de flux précis : source, destination, protocole, port, direction et heure.

Les journaux valent mieux que les suppositions. Les journaux de session du pare-feu consignent les autorisations et les refus avec les identifiants de règle. Une ligne de journal de refus nommant la règle exacte clôt les débats sur l'équipement qui a bloqué un flux. L'absence totale de ligne de journal pour un flux suggère que le chemin n'a jamais traversé ce pare-feu. Les journaux de traduction NAT ajoutent des preuves de correspondance d'adresses en périphérie. La synchronisation des horloges entre équipements rend possible la corrélation temporelle des journaux. Collez mot pour mot les tuples et les horodatages dans les escalades.

Les autorisations temporaires de test suivent la discipline du changement. Ouvrez le flux le plus étroit possible pour la fenêtre la plus courte avec un propriétaire et une expiration. Retestez le flux initial. Supprimez l'autorisation et confirmez sa suppression dans les journaux. Les ouvertures permanentes `any any` installées pendant des pannes reviennent plus tard comme des vulnérabilités lorsque personne n'est responsable de leur retrait. Les réponses d'examen privilégient les règles ciblées, journalisées et temporaires plutôt que de larges brèches permanentes dans toute mise en situation offrant ce choix.

## Comment cela fonctionne en pratique

Démontrez le comportement des règles avec des tests d'écho bornés et des tests de service depuis Windows. Un silence à l'écho parallèlement à un trafic web fonctionnel démontre une politique ICMP plutôt que l'arrêt du serveur.

```
Windows flow tests
ping 192.168.20.1
ping 10.30.5.25
nslookup fileserver

Flow tuple for escalation
Source PC 192.168.20.44 to server 10.30.5.25
TCP destination port 445 at incident time
Result: timeout, gateway replies normal
Request: firewall log line for tuple
```

Le succès de l'écho vers la passerelle prouve le chemin local. Le silence de l'écho distant est une preuve faible selon les usages de filtrage ICMP. Le tuple d'escalade précise le protocole et le port afin que les journaux puissent confirmer un refus ou une absence de routage. La réussite de `nslookup` disculpe le DNS. Le nouveau test du navigateur ou du partage après une autorisation encadrée ferme la boucle. L'ordre des preuves respecte chaque couche que le pare-feu peut contrôler.

| Élément de règle | Exemple | Effet | Indice dans le ticket |
| --- | --- | --- | --- |
| Autoriser un flux étroit | LAN vers serveur TCP 445 | Le service nommé s'ouvre | Fonctionne après changement encadré |
| Refus avant autorisation | Refus large masque autorisation ciblée | Le flux prévu reste bloqué | Numéro de règle dans les journaux |
| Refus implicite | Aucune correspondance en fin de liste | Entrant non sollicité rejeté | L'état couvre uniquement les réponses |
| Franchissement de zone | Internet vers segment serveurs | La politique s'applique à la frontière | Flux intra-VLAN exempté |

## Pièges courants

- Accuser un pare-feu pour du trafic intra-VLAN qui ne le traverse jamais.
- Ouvrir des autorisations `any to any` pendant les pannes sans date d'expiration.
- Interpréter un silence au ping comme une panne totale du chemin.
- Écrire des refus larges au-dessus d'autorisations ciblées et chercher des causes fantômes.
- Escalader sans le tuple source, destination, protocole et port.

## Points clés de l'examen

- La première correspondance l'emporte dans les listes ordonnées de règles.
- Le refus implicite clôt le trafic sans correspondance.
- Les pare-feu avec état (stateful) admettent les réponses aux flux autorisés.
- Les ports désignent les services dans les tuples de politique.
- Les zones définissent où la politique s'applique.

## Résumé

- Des pannes partielles traduisent généralement des autorisations partielles.
- Les lignes de journal identifient par numéro les règles décisives.
- Des autorisations de test étroites et temporaires valent mieux que des trous permanents.
- Le silence ICMP est une preuve compatible avec une politique de filtrage.
- Les tuples et les horodatages rendent les escalades immédiatement exploitables.
