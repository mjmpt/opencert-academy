---
id: ccst-l-4.3
exam: ccst-net
lang: pt-br
title: "Portas em dispositivos de rede"
summary: "Identifique portas console, serial, fibra, Ethernet, USB, SFP e PoE em dispositivos de rede e explique seus papéis de gerenciamento e tráfego."
---

## Cenário

Um switch substituto chega em uma caixa simples. A frente mostra fileiras de tomadas idênticas, dois encaixes menores com transceptores já instalados, uma porta console azul, uma entrada USB e uma etiqueta mencionando PoE. O engenheiro pede ao novo técnico para conectar o notebook, a fibra de uplink e um telefone de mesa sem abrir o manual. Identificar portas é visão profissional. Portas de gerenciamento diferem de portas de tráfego. Transceptores removíveis diferem de portas elétricas fixas. O fornecimento de energia muda o que um cabo pode fazer. Erros vão de um telefone mudo até um bloqueio de gerenciamento durante uma janela de mudança.

## O que você precisa saber

### Portas de tráfego: Ethernet, fibra e gaiolas SFP

Portas Ethernet fixas transportam tráfego em cobre por tomadas RJ-45. As velocidades vão de Fast Ethernet, passando por gigabit e multigigabit, até 10 gigabit em cobre em hardware compatível. Portas de dupla finalidade combinam uma tomada de cobre com um encaixe de fibra de modo que apenas um caminho fica ativo, um projeto que pega quem conecta ambos esperando agregação. Agrupamentos no painel frontal às vezes compartilham rótulos entre portas adjacentes. Leia os números impressos em vez de contar tomadas no olho.

SFP é um padrão de transceptor conectável de pequeno fator de forma. Uma gaiola SFP aceita um módulo substituível a quente (hot-swappable) por enlace, permitindo que um mesmo projeto de switch atenda cobre, fibra multimodo, fibra monomodo ou ótica de longo alcance pela escolha do módulo. SFP+ cobre classes de 10 gigabit, enquanto famílias QSFP cobrem taxas agregadas maiores por meio de breakout ou ótica paralela. O módulo na gaiola define o meio e a distância. Cobre Cat6 por um transceptor elétrico estilo SFP obedece aos limites de distância do cobre. Fibra pela mesma gaiola obedece às regras da fibra. A gaiola é intercambiável. O módulo é a especificação.

Uplinks merecem cuidado especial porque interligam switches ou conectam a entregas de provedores. Módulos SFP de fibra frequentemente atendem a enlaces entre prédios onde isolamento elétrico e distância importam. Uplinks de cobre atendem a conexões curtas dentro do rack entre um switch e um roteador. Registre o tipo de módulo e o modo da fibra no mapa de portas. Um SFP sobressalente do modo errado na gaiola produz um enlace apagado que se comporta como falha de cabo até que o rótulo do módulo seja lido.

### Portas de gerenciamento: console, serial, USB e caminhos auxiliares

A porta console oferece acesso local fora de banda à interface de linha de comando, independente de endereçamento IP e do estado da rede. Portas console da Cisco historicamente usam um conector estilo serial proprietário com cabo rollover azul correspondente, hoje acompanhadas por portas console USB em muitos modelos. O acesso por console recupera senhas esquecidas, repara configurações corrompidas e gerencia dispositivos durante quedas da rede. Segurança física, portanto, protege o acesso por console. Qualquer pessoa que possa conectar-se ao console controla a configuração do dispositivo.

Portas seriais aparecem como interfaces legadas, resquícios de entrega WAN serial e variantes seriais de console conforme a época e o modelo. Portas AUX historicamente davam suporte a gerenciamento por modem. O gerenciamento moderno prefere interfaces Ethernet de gerenciamento, Secure Shell pela rede e plataformas de gerenciamento em nuvem. Portas USB em switches e roteadores servem para transferência de arquivos de imagens de firmware, backups de configuração, recuperação de inicialização e, às vezes, armazenamento externo ou modems celulares USB para caminhos fora de banda. Armazenamento USB guarda configurações sem criptografia em muitos projetos, portanto aplicam-se regras de manuseio.

Portas Ethernet de gerenciamento em alguns dispositivos ficam separadas do encaminhamento de tráfego e respondem apenas em sub-redes de gerenciamento. Redes de gerenciamento fora de banda mantêm os switches alcançáveis durante incidentes de tráfego. Nomear o caminho de gerenciamento nos chamados evita o erro clássico de configurar um endereço IP de tráfego e então perder suposições de alcançabilidade do console. Salve configurações antes de fazer experimentos. O console é a rede de segurança que torna a depuração ousada recuperável.

### Portas de energia e fornecimento PoE

Power over Ethernet fornece energia elétrica e dados sobre o mesmo cabeamento de par trançado. Gerações do padrão aumentam a energia disponível por porta para access points mais potentes, câmeras com movimento horizontal e vertical e telefones com visor. Uma porta de switch PoE só energiza um dispositivo conectado depois que detecção e classificação negociam o contrato, a menos que modos legados de energia forçada intervenham. O orçamento total de PoE do switch limita quantos dispositivos exigentes podem operar em consumo máximo ao mesmo tempo. Um telefone que inicializa e depois reinicia sob carga pode estar excedendo o orçamento após vizinhos entrarem no switch.

Indicadores de porta PoE e contadores de gerenciamento pertencem aos chamados de telefone e access point. Verifique a categoria do cabo e a condição dos pares porque pares danificados que passam dados em baixa velocidade podem falhar no fornecimento de energia. Verifique o consumo do dispositivo em relação ao orçamento. Verifique o estado de energia da porta na interface de gerenciamento com orientação do engenheiro. Injetores midspan adicionam PoE a switches sem PoE para dispositivos individuais. Splitters extraem energia para dispositivos finais sem PoE, com ressalvas de compatibilidade de tensão nos manuais.

Portas de energia elétrica completam o quadro. Entrada AC e cabos de alimentação removíveis alimentam a fonte do dispositivo. Modelos alimentados em DC atendem contextos de telecomunicações e veículos. Fontes redundantes dividem carga ou ficam em espera conforme o projeto. A sequência de energização após quedas pode sobrecarregar circuitos quando todas as fontes puxam corrente de partida juntas. A restauração escalonada em grandes racks é trabalho de instalações coordenado com planos de rede. Saber ler a energia no painel frontal inclui saber qual cabo pertence a qual rótulo de fonte.

## Como funciona na prática

Conecte um notebook via console para recuperação enquanto a rede de tráfego está fora do ar e, em seguida, conecte um uplink identificando o tipo de módulo SFP instalado.

```
Console session concept in Terminal
screen /dev/ttyUSB0 9600

Linux serial listing
ls /dev/ttyUSB*
dmesg tail lines omitted in ticket notes

Port map entry
Gi1/1/1 SFP LC multimode module fitted
Gi1/0/48 RJ-45 PoE phone drop
```

O acesso de terminal pelo dispositivo serial USB alcança o console sem nenhum caminho IP. A entrada do mapa de portas registra que Gi1/1/1 espera fibra porque o módulo instalado é óptico, enquanto Gi1/0/48 espera cobre com energia. Decisões de cabeamento seguem evidências de módulo e rótulo em vez de suposições pelo formato da tomada. Um uplink de fibra apagado começa então com verificações de modo, polaridade e conector. Um telefone morto começa com verificações de orçamento PoE e pares do cabo. Cada classe de porta possui uma primeira pergunta.

| Classe de porta | Transporta | Conector típico | Primeira pergunta |
| --- | --- | --- | --- |
| Console | Sessão de gerenciamento | Estilo serial ou USB | Consigo acessar a CLI com a rede fora do ar |
| Tráfego Ethernet | Quadros sobre cobre | RJ-45 | O enlace está ativo na velocidade projetada |
| Gaiola SFP | Tráfego dependente do módulo | Módulo com face LC, SC ou RJ-45 | Qual módulo está instalado |
| Dispositivo USB | Arquivos, imagens, recuperação | Tomada tipo USB | O que a política permite aqui |
| Ethernet PoE | Tráfego mais energia | RJ-45 com estado de energia | O orçamento e o fornecimento são adequados |

## Armadilhas comuns

- Conectar os dois lados de um par de porta de dupla finalidade esperando dois enlaces.
- Olhar apenas a gaiola SFP e ignorar o tipo de módulo instalado.
- Deixar o acesso console fisicamente exposto em áreas públicas.
- Culpar um telefone antes de verificar orçamento e fornecimento PoE.
- Transportar arquivos de configuração em mídias USB soltas sem política.

## Foco no exame

- Portas console fornecem acesso CLI fora de banda.
- Ethernet fixa é cobre. Gaiolas SFP recebem módulos intercambiáveis.
- O módulo instalado define meio, modo e distância.
- USB serve para imagens, recuperação e arquivos conforme política do modelo.
- PoE acrescenta energia negociada dentro de um orçamento do switch.

## Resumo

- Caminhos de gerenciamento ficam separados dos caminhos de tráfego no planejamento.
- Rótulos de módulos pertencem aos mapas de portas.
- Portas de dupla finalidade ativam apenas um caminho.
- Kits de console são infraestrutura de recuperação, não bagunça.
- Evidências de energia pertencem aos chamados de dispositivos finais.
