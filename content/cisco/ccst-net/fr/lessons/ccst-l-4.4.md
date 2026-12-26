---
id: ccst-l-4.4
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-4.4
lang: fr
title: Notions de base du routage
summary: Expliquer les passerelles par défaut, la remise locale par rapport à la remise distante et les switches de couche 2 par rapport aux switches
  de couche 3 dans le routage de base.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/ipconfig
  title: ipconfig (Windows Commands)
  checked: 2026-12-09
  expect:
  - subnet mask
  - default gateway
  - Dynamic Host Configuration Protocol (DHCP)
- url: https://www.rfc-editor.org/rfc/rfc1918.txt
  title: Address Allocation for Private Internets (RFC 1918)
  checked: 2026-12-09
  expect:
  - private address space
- url: https://www.rfc-editor.org/rfc/rfc4861.txt
  title: Neighbor Discovery for IP Version 6 (RFC 4861)
  checked: 2026-12-09
  expect:
  - Neighbor Discovery
  - IPv6
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scénario
Un employé déplace son ordinateur portable du rez-de-chaussée vers un bureau du premier étage. Le câble est plus long, la prise murale est neuve et l'employé appelle pour signaler qu'Internet fonctionne toujours mais que le serveur de fichiers de l'équipe ne répond plus. Le serveur de fichiers se trouve dans le sous-réseau du rez-de-chaussée. Le bureau déplacé se trouve dans un sous-réseau du premier étage dont la passerelle est un switch de couche 3 desservant une zone historique. La moitié du problème relève de l'adressage. L'autre moitié relève de la couche de l'équipement. Le routage décide entre réseaux. La commutation décide à l'intérieur d'un même réseau. L'examen vérifie cette phrase sous de nombreuses formes.
:::

## Ce qu'il faut savoir

### La remise locale ne nécessite aucun routeur

Un hôte compare l'adresse IP de destination avec sa propre adresse et son masque. Si la destination appartient au réseau local, l'hôte résout directement l'adresse MAC de destination via ARP en IPv4 ou Neighbor Discovery en IPv6 et envoie les trames directement au pair. Les switches acheminent ces trames à l'intérieur du domaine de diffusion. Aucune passerelle par défaut n'intervient. Les serveurs de fichiers, imprimantes et points d'accès situés sur le même sous-réseau continuent donc de fonctionner lors des pannes de routeur, un fait d'isolation très utile durant les incidents.

Si la destination se situe hors du réseau local, l'hôte envoie les paquets à sa passerelle par défaut. La trame du premier saut part vers l'adresse MAC de la passerelle. La passerelle lit l'adresse IP de destination, consulte sa table de routage et transmet le paquet vers le saut suivant. Chaque routeur répète cette décision et reconstruit l'en-tête de couche liaison. Le dernier routeur remet le paquet sur le LAN de destination vers l'adresse MAC finale ou la passerelle de ce LAN. Le caractère local ou distant résulte d'une comparaison de masque effectuée pour chaque paquet, non d'une propriété fixe de l'équipement.

Les erreurs de configuration de passerelle par défaut produisent exactement les symptômes prévus par cette logique. Une adresse de passerelle erronée envoie le trafic distant vers un hôte ou une adresse vide incapable de router. Une passerelle manquante laisse le trafic local fonctionner alors que tout trafic distant échoue. Une adresse de passerelle située dans un autre sous-réseau que celui défini par le masque de l'hôte contredit la conception de base même si certains systèmes l'acceptent à la saisie. La preuve dans le ticket est simple : effectuez un ping vers la passerelle, puis vers un hôte distant par adresse IP, puis testez le service par son nom.

### Tables de routage et décisions de saut suivant

Une table de routage répertorie les réseaux de destination, les longueurs de préfixe ou masques, les adresses de saut suivant, les interfaces de sortie et les valeurs de préférence appelées métriques ou distance administrative selon la terminologie constructeur. Les routes connectées décrivent les sous-réseaux directement rattachés. Les routes statiques sont saisies par les administrateurs pour des chemins connus. Les protocoles dynamiques apprennent des routes auprès des voisins. La route par défaut `0.0.0.0/0` correspond à toute destination non couverte par un préfixe plus long. La règle directrice est la correspondance du préfixe le plus long (longest prefix match) : la route la plus spécifique l'emporte quel que soit l'ordre d'affichage dans une table.

Les routeurs assurent le transfert entre domaines de diffusion et entre portées d'adresses de couche réseau. Ils décrémentent le champ Time to Live (TTL) en IPv4. À zéro, le paquet est écarté et un message ICMP Time Exceeded peut être renvoyé, comportement exploité par `traceroute`. IPv6 utilise un champ Hop Limit dans un but équivalent. Les routeurs interviennent également dans le NAT aux frontières et dans les listes de contrôle d'accès (ACL) qui filtrent le trafic routé. Un équipement de couche 3 modifie donc le chemin et parfois le traitement du paquet, contrairement à un pur switch.

L'asymétrie mérite de la vigilance. Le trafic retour exige une route de retour. Des règles de pare-feu unidirectionnelles, des états NAT et des chemins opérateur asymétriques rompent la symétrie des échanges même lorsque les requêtes ping sortantes partent correctement. Les tickets qui ne consignent que des tests sortants passent à côté des pannes de chemin retour. Testez les deux sens avec des extrémités nommées et notez où les réponses s'arrêtent. Un `traceroute` depuis chaque côté, recueilli avec l'aide de l'ingénieur, transforme l'asymétrie en coordonnées précises.

### Switches de couche 2 par rapport aux switches de couche 3

Un switch de couche 2 transfère les trames selon l'adresse MAC à l'intérieur d'un ou plusieurs domaines de diffusion VLAN. Il apprend les adresses MAC source par port, inonde les trames unicast inconnues et de diffusion (broadcast) au sein du VLAN et filtre les destinations connues. Il ne possède aucune table de routage IP pour les sous-réseaux d'hôtes ordinaires, bien qu'il puisse disposer d'une adresse IP de gestion pour son administration. Cette adresse de gestion sert à joindre le switch, jamais à router le trafic des hôtes. Confondre l'adressage de gestion avec le service de passerelle constitue une erreur fréquente chez les débutants.

Un switch de couche 3 route les paquets entre VLAN au niveau matériel à pleine vitesse sur les architectures modernes. Les interfaces routées portent directement des sous-réseaux IP. Les interfaces virtuelles commutées (SVI) donnent à chaque VLAN une adresse de passerelle sur le switch. Des routes statiques relient le switch aux routeurs cœur ou aux pare-feu. Les ports d'accès continuent de commuter les trames à l'intérieur d'un VLAN. Un même châssis assure ainsi les deux fonctions sur des types d'interfaces différents. Les questions d'examen demandent quel équipement route entre les VLAN. La réponse est le switch de couche 3 ou le routeur portant ces passerelles de VLAN.

Le choix dépend de l'échelle et des politiques. Les petits sites routent sur un routeur ou un pare-feu en bordure et commutent tout localement en couche 2. Les architectures de campus routent entre les VLAN de bâtiment sur des switches de distribution de couche 3 et gardent les switches d'accès en couche 2. Les architectures cloud placent le routage dans des équipements virtuels et des fabriques d'opérateur. La règle de premier niveau reste universelle : les trames dans un domaine de diffusion demandent de la commutation, les paquets entre sous-réseaux demandent du routage, et l'adresse de passerelle désigne l'équipement qui assure cette seconde fonction.

## Comment cela fonctionne en pratique

Prouvez la remise locale par rapport à la remise distante depuis un PC Windows. Effectuez un ping vers une imprimante du même sous-réseau, vers la passerelle puis vers un serveur de bureau distant par adresse IP.

```
Tests de connectivité Windows
ipconfig
ping 192.168.20.50
ping 192.168.20.1
ping 10.30.5.25
tracert 10.30.5.25
```

Une réponse de l'imprimante prouve la remise locale sans routeur. Une réponse de la passerelle prouve la disponibilité du routage au premier saut. Une réponse de `10.30.5.25` prouve le chemin routé complet ainsi que la route retour. `tracert` affiche chaque saut de routage par adresse, confirmant où le paquet change de réseau. Si l'imprimante répond mais pas la passerelle, le câblage, le VLAN ou l'adressage de passerelle porte la panne. Si la passerelle répond mais pas le serveur distant, les tables de routage, les pare-feu, les tunnels ou le LAN distant concentrent les vérifications suivantes.

| Point de décision | Comportement de l'hôte | Équipement impliqué | Signification en cas d'échec |
| --- | --- | --- | --- |
| Destination dans le sous-réseau local | Résoudre la MAC du pair directement | Switches uniquement | Panne de liaison, de VLAN ou du pair |
| Destination distante | Trame vers la MAC de la passerelle | Routeur passerelle ou switch de couche 3 | Défaut de passerelle ou de routage |
| Passerelle répond, distant muet | Le paquet part correctement | Équipements au-delà du premier saut | Route, pare-feu, tunnel, LAN distant |
| Local fonctionne durant panne routeur | Aucune passerelle sur le trajet | Aucun pour ce flux | Comportement normal, à utiliser comme preuve |

:::predict Un ordinateur portable accède à l'imprimante 192.168.20.50 et à la passerelle 192.168.20.1, mais le serveur distant 10.30.5.25 ne répond pas. Quelle fonction réseau faut-il ensuite examiner ?
Le commutateur local et le premier saut semblent fonctionner. Examinez le chemin routé, les règles et la route de retour avec l'ingénieur réseau.
:::

:::warning Pièges courants
- Envoyer le trafic d'un même sous-réseau vers la passerelle dans les explications.
- Traiter l'adresse IP de gestion d'un switch comme une passerelle pour les hôtes.
- Oublier les routes de retour lorsque les tests sortants réussissent.
- Lire les tables de routage de haut en bas au lieu de retenir d'abord le préfixe le plus long.
- Accuser le câble du bureau déplacé alors que seul l'adressage distant a changé.
:::

:::exam-lens Points clés de l'examen
- La comparaison avec le masque décide du caractère local ou distant pour chaque paquet.
- La passerelle par défaut reçoit les trames destinées aux réseaux distants.
- La correspondance du préfixe le plus long sélectionne la route.
- Les switches de couche 2 transfèrent les trames à l'intérieur des VLAN.
- Les switches de couche 3 routent entre VLAN et sous-réseaux.
:::

## Résumé

- Un succès local pendant une panne de routeur est une preuve diagnostique précieuse.
- Une passerelle erronée ou manquante coupe uniquement le trafic distant.
- Les tables de routage contiennent des routes connectées, statiques et apprises.
- Les chemins de retour doivent être testés explicitement.
- `traceroute` localise les pannes routées saut par saut.
