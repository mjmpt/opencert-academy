---
id: ccst-l-4.2
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-4.2
lang: pt-br
title: Cabeamento a partir de um diagrama de rede
summary: Use um diagrama de rede fornecido para conectar cabos de manobra entre switches e roteadores em pequenas topologias, incluindo energia
  e layout de rack.
origin: ai-draft
sources:
- url: https://www.rfc-editor.org/rfc/rfc894.txt
  title: Transmission of IP Datagrams over Ethernet Networks (RFC 894)
  checked: 2026-12-09
  expect:
  - Standard for the Transmission of IP Datagrams over Ethernet Networks
  - Ethernet
- url: https://www.kernel.org/doc/html/latest/networking/index.html
  title: Networking (Linux Kernel Documentation)
  checked: 2026-12-09
  expect:
  - Networking
  - Ethernet
- url: https://man7.org/linux/man-pages/man8/ip.8.html
  title: ip(8) Linux manual page
  checked: 2026-12-09
  expect:
  - network devices
  - routing
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Cenário
Um engenheiro desliza um diagrama de uma página sobre a mesa. Dois switches de acesso, um roteador, dois patch panels e uma fileira de pontos de parede etiquetados precisam se tornar uma pequena rede funcional antes de a equipe chegar. Cada cabo tem início e fim nomeados. Réguas de energia ficam no lado correto do rack. Nada é improvisado. A leitura de diagramas transforma um emaranhado de cabos azuis em uma sequência: energia por último, patch de cobre por etiqueta, fibra por par etiquetado, conexões de patch panel pelo mapa de portas. O exame chama isso de conectar cabos apropriados a partir de um diagrama de engenheiro, e a pontuação recompensa ordem e etiquetagem tanto quanto velocidade.
:::

## O que você precisa saber

### Lendo o diagrama antes de tocar em um cabo

Um diagrama de pequena topologia mostra dispositivos, interfaces, tipos de cabo e dispositivos finais. Leia primeiro os nomes dos dispositivos, como SW1, SW2 e R1, depois os rótulos de interface, como Gi1/0/1 ou a lista de interfaces WAN nomeadas do roteador fornecida pelo engenheiro. Acompanhe cada linha de uma caixa de dispositivo até a próxima e observe o meio indicado na linha: patch de cobre, par de fibra, console ou energia. Observe as portas que devem permanecer vazias para crescimento futuro. Observe os números dos patch panels e os rótulos dos pontos de parede. Um diagrama sem rótulos de interface ainda restringe o pareamento entre dispositivos, e o chamado deve registrar as portas escolhidas.

O layout físico do rack segue a lógica de fluxo de ar e manutenção. Espaços de ventilação permanecem desobstruídos. Switches pesados ficam na parte inferior, onde trilhos e prateleiras os sustentam. Patch panels ficam próximos aos switches que alimentam para manter os cabos curtos. A distribuição de fibra fica separada dos patch cords de cobre onde o espaço permite. A distribuição de energia vai para réguas protegidas com folga para laços de serviço. Organizadores de cabos seguram feixes sem esmagar o fechamento das portas. Fotografe a frente finalizada antes de fechar as portas para que a próxima visita comece com evidências em vez de memória.

O planejamento de energia precede o cabeamento de dados. Confirme tensão, quantidade de tomadas, capacidade do disjuntor e cobertura de nobreak para dispositivos de rede dos quais telefones e access points dependem. Switches PoE alimentam telefones e access points pelos cabos de dados, portanto esses cabos transportam energia além de tráfego. Etiquete as réguas de energia e registre quais dispositivos compartilham cada circuito. Um rack arrumado em um único circuito sobrecarregado falha inteiro durante uma pane que réguas etiquetadas teriam localizado em segundos.

### Conectorização correta de cobre, fibra e console

Patch cords de cobre ligam portas de switch a patch panels, patch panels por lances horizontais a tomadas de parede e tomadas de parede a dispositivos. Cabos curtos e etiquetados reduzem desordem e risco de diafonia. Acomode os cabos com laços de serviço em vez de dobras apertadas. Mantenha os cabos longe de bordas metálicas cortantes. Teste a velocidade negociada de cada novo enlace após o encaixe. Uma luz de enlace sem a velocidade esperada sugere limites de categoria, pares danificados ou cabo feito para sinalização mais antiga. Substitua e teste novamente antes de escalar teorias de configuração.

O cabeamento de fibra usa tipos de conector e modos correspondentes nas duas pontas, respeita a polaridade e mantém tampas protetoras nas pontas sem uso. Cabos multimodo conectam ótica multimodo. Cabos monomodo conectam ótica monomodo. Misturar modos e conectores cria perda de sinal. Limites de raio de curvatura evitam que microdobras façam o sinal vazar do vidro. O trabalho com fibra para na limpeza, encaixe e inspeção visual para a equipe de nível inicial. Medição de luz e fusão pertencem a técnicos de fibra treinados com instrumentos adequados.

Cabos de console fornecem gerenciamento fora de banda quando o acesso pela rede falha. Um cabo de console etiquetado de um notebook para a porta de console do switch permite trabalho de recuperação sem perturbar enlaces de produção. Adaptadores seriais e cabos de console USB são comuns em kits. Mantenha um kit de console testado no armário do rack com um perfil conhecido de notebook funcional. O diagrama pode omitir cabos de console por serem temporários. O plano ainda deve indicar qual porta pertence a qual dispositivo para que a recuperação comece em minutos.

### Pequenas topologias e ordem de verificação

Topologias em estrela penduram cada dispositivo de acesso em um switch central ou stack. Projetos em estrela estendida encadeiam switches de acesso a partir de switches de distribuição em locais maiores. Padrões em anel aparecem no cabeamento de stack e em alguns projetos resilientes. Padrões em malha aparecem entre dispositivos de núcleo onde múltiplos caminhos protegem o serviço. Ler o formato prevê o escopo de falha. Um switch central com falha apaga toda a estrela. Um switch de acesso com falha apaga um armário. Um cabo de anel de stack rompido degrada a redundância antes de interromper o serviço.

A verificação segue a ordem de energização. Aplique energia primeiro aos dispositivos de núcleo, aguarde os indicadores de sistema passarem pela inicialização, depois conecte uplinks, depois enlaces de acesso e, por fim, dispositivos finais. Confirme as luzes de enlace comparando linha por linha com o diagrama. Confirme velocidades negociadas nos enlaces voltados para hosts. Peça ao engenheiro saídas de comandos `show` nos uplinks quando houver acesso de gerenciamento. Teste um dispositivo final por switch e um dispositivo final por grupo de pontos de parede. Registre as portas realmente usadas ao lado dos rótulos do diagrama para que a documentação envelheça bem.

Disciplina de mudança protege o próximo incidente. Etiquete as duas pontas de cada novo cabo. Atualize o mapa de portas. Ensaque cabos removidos com anotações em vez de perder evidências de falha em uma caixa de peças. Fotografe a frente e a traseira do rack quando relevante. Registre portas e cabos sobressalentes. O diagrama deixa de ser um artefato de projeto e se torna a memória do local que a equipe de suporte consulta anos depois, quando o instalador original já seguiu adiante.

## Como funciona na prática

Conecte a porta 24 do switch SW1 à porta 24 do patch panel PP1 para o ponto de parede W24 e, em seguida, verifique o enlace e a velocidade negociada a partir do PC da mesa.

```
Linhas do diagrama
SW1 Gi1/0/24 até a porta 24 do PP1
Porta 24 do PP1 até o ponto de parede W24 pelo cabeamento horizontal fixo
W24 até o PC da mesa por patch cord curto

Sessão de verificação
ip link show
ping -c 4 192.168.20.1
```

Enlace no switch mais enlace no PC comprova o encaixe dos cabos e a continuidade do lance. A velocidade negociada nos detalhes do `ip link` ou nas configurações da interface deve corresponder ao projeto para aquela classe de PC. Um resultado de 100 Mbit/s onde gigabit foi projetado envia o técnico de volta à categoria do cabo e à condição dos pares. O ping ao gateway comprova então os caminhos de camada 2 e camada 3 pelo novo enlace. Diagrama, luzes, velocidade, ping: cada veredito libera o próximo passo.

| Elemento do diagrama | Significado na prática | Ação de cabeamento | Verificação |
| --- | --- | --- | --- |
| Caixa de dispositivo com rótulo de interface | Ponto inicial ou final nomeado | Conectar exatamente naquela porta | Luz de enlace na porta nomeada |
| Linha de cobre entre caixas | Caminho de manobra Ethernet | Cabo direto etiquetado | Verificação de velocidade negociada |
| Linha de fibra com marcas de par | Enlace óptico | Cabos de modo correspondente, polaridade mantida | Estado do enlace, teste treinado se apagado |
| Número de patch panel | Manobra de cabeamento fixo | Patch cord curto pelo mapa de portas | Teste de enlace do ponto de parede ao PC |
| Rótulo da régua de energia | Escopo de alimentação e circuito | Distribuir carga pelo plano, etiquetar saída | Indicadores de inicialização aprovados |

:::predict O diagrama mapeia SW1 Gi1/0/24 através de PP1, porta 24, até o ponto de parede W24, mas o PC da mesa informa um link de 100 Mbit/s, embora se espere gigabit. Que evidência deve ser verificada primeiro?
Confirme a categoria do cabo de conexão e o estado dos pares. Depois, compare as duas pontas com o diagrama antes de investigar a configuração.
:::

:::warning Armadilhas comuns
- Conectar por proximidade em vez de seguir os rótulos do diagrama.
- Dobrar cabos de fibra mais apertado do que o raio de curvatura permite.
- Energizar tudo de uma vez antes da verificação da inicialização.
- Deixar cabos antigos conectados sem registro de finalidade.
- Esquecer kits de console até o momento em que o acesso de gerenciamento é necessário.
:::

:::exam-lens Foco no exame
- Diagramas nomeiam dispositivos, interfaces, meios e dispositivos finais.
- O layout do rack protege fluxo de ar, sustentação e laços de serviço.
- Manobras de cobre seguem mapas de portas dos painéis. Fibra segue modo e polaridade.
- A ordem de energia é núcleo primeiro, uplinks depois, acesso por último.
- As duas pontas de cada cabo recebem etiquetas.
:::

## Resumo

- A sequência supera a velocidade no trabalho de montagem física.
- Verificações de enlace e velocidade condicionam testes de camadas superiores.
- Fotografias e mapas de portas preservam a montagem.
- Portas e cabos sobressalentes fazem parte do projeto.
- O acesso por console é planejado antes de ser necessário.
