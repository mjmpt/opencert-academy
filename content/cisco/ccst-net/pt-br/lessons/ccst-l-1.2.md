---
id: ccst-l-1.2
exam: ccst-net
lang: pt-br
title: "Largura de banda, throughput, latência e atraso"
summary: "Separe largura de banda de throughput e explique latência, atraso, jitter, testes de velocidade e resultados do Iperf."
---

## Cenário

Uma clínica relata que seu teste de velocidade de internet mostra 300 Mbit/s de download, mas a equipe diz que o aplicativo de agendamento parece lento durante horários de pico. Os arquivos acabam chegando, porém as telas congelam por dois segundos de cada vez. O chamado não registra erros nem avisos de perda de pacotes. O técnico precisa explicar por que um resultado alto no teste de velocidade pode coexistir com uma experiência ruim para o usuário. A resposta está em separar capacidade de taxa alcançada, e taxa de capacidade de resposta. Largura de banda descreve um teto. Throughput descreve a taxa efetivamente entregue. Latência e atraso descrevem tempo. Jitter descreve a variação desse tempo. Um caminho rápido, porém variável, ainda pode parecer com defeito.

## O que você precisa saber

### Largura de banda é capacidade, throughput é resultado

Largura de banda é a taxa máxima de dados que um enlace ou caminho pode transportar, geralmente medida em bits por segundo com prefixos como kbit/s, Mbit/s ou Gbit/s. Um enlace Ethernet de 1 Gbit/s tem largura de banda de um bilhão de bits por segundo antes da sobrecarga e da contenção. Throughput é a taxa efetivamente alcançada em uma transferência específica durante um intervalo específico. O throughput está sempre igual ou abaixo da menor largura de banda ao longo do caminho, e sobrecargas, retransmissões, limites do servidor, velocidade de disco e tráfego concorrente puxam esse valor para baixo. Quando uma questão apresenta a velocidade de um enlace e uma taxa de transferência observada, a taxa observada é o throughput.

Goodput é um termo mais restrito que considera apenas dados úteis da aplicação, excluindo cabeçalhos de protocolo e retransmissões. Itens de nível inicial podem usar throughput de forma ampla, mas a distinção importa quando uma transferência de arquivo grande preenche um enlace rápido e ainda assim um administrador relata uma taxa útil menor. Cabeçalhos consomem capacidade. Retransmissões TCP consomem capacidade sem entregar nada novo. Um caminho pode estar ocupado e ainda assim entregar um goodput modesto. Nomear a métrica corretamente evita conclusões falsas a partir da luz de link ou da velocidade negociada da interface.

Bits e bytes causam erros evitáveis. Taxas de rede usam bits por segundo. Tamanhos de arquivos em disco frequentemente usam bytes. Um byte equivale a oito bits. Um enlace de 100 Mbit/s não consegue mover um arquivo de 100 MB em um segundo. Ele move no máximo 12,5 MB por segundo antes da sobrecarga. Gerenciadores de download que mostram MB por segundo ao lado de uma especificação em Mbit por segundo estão descrevendo a mesma transferência em unidades diferentes. Sempre converta antes de comparar um teste de velocidade com o tempo de cópia de um arquivo.

### Latência, atraso, tempo de ida e volta e jitter

Latência é o tempo gasto para os dados viajarem da origem até o destino. Atraso costuma ser usado como sinônimo em material de nível inicial, embora engenheiros às vezes dividam o atraso em partes de processamento, enfileiramento, transmissão e propagação. O tempo de ida e volta (round trip time) medido pelo ping inclui a viagem de retorno, portanto é aproximadamente o dobro da viagem de ida somado ao processamento nas duas pontas. Um ping para um gateway local frequentemente retorna em menos de alguns milissegundos. Um ping atravessando um continente pode levar dezenas ou centenas de milissegundos. Voz e área de trabalho remota interativa sofrem quando a latência cresce, mesmo que o throughput permaneça alto.

Jitter é a variação da latência entre pacotes sucessivos. Um atraso constante de 50 ms pode ser mais fácil de lidar do que um atraso oscilando entre 5 ms e 120 ms, porque buffers de jitter e a temporização da conversa esperam chegada previsível. Perda de pacotes é uma métrica separada. Reprodução de mídia, voz e chamadas de vídeo degradam primeiro por causa de jitter e perda, enquanto uma transferência de arquivo em massa sofre principalmente com throughput menor e tempo de retransmissão. Itens de exame que mencionam voz picotada com um teste de velocidade rápido geralmente apontam para jitter ou perda, e não para largura de banda.

O atraso também tem um piso físico. Sinais viajam pela fibra a cerca de dois terços da velocidade da luz no vácuo, e os componentes eletrônicos adicionam tempo de processamento. O atraso de enfileiramento cresce quando o buffer de saída de um roteador enche mais rápido do que o enlace consegue esvaziá-lo. Bufferbloat descreve filas grandes que mantêm o throughput alto enquanto a latência dispara sob carga. Um teste de velocidade executado em um caminho ocioso pode mostrar latência baixa. O mesmo teste iniciado enquanto uploads saturam o enlace pode mostrar latência muito maior. As condições importam tanto quanto os números.

### Testes de velocidade e Iperf respondem perguntas diferentes

Um teste de velocidade no navegador geralmente mede o throughput até um servidor de teste do provedor, muitas vezes usando várias conexões TCP paralelas, e informa download, upload e um valor de latência baseado em ping. Ele responde a uma pergunta de consumo sobre o enlace de acesso sob condições de teste. Ele não comprova que um servidor específico do escritório, um túnel VPN ou uma aplicação tenha bom desempenho. Os resultados variam conforme o servidor de teste escolhido, a hora do dia, a qualidade do Wi-Fi, a capacidade do dispositivo e o uso de um único fluxo ou de vários fluxos paralelos.

O Iperf mede o throughput entre dois endpoints sob condições controladas. Um servidor executa o iperf3 em modo servidor e um cliente executa testes com duração, direção, fluxos paralelos e, às vezes, datagramas UDP com uma taxa alvo escolhida. O Iperf na LAN pode isolar se uma transferência lenta é causada pela rede local ou pelo caminho da internet. O Iperf para uma filial pode comparar as duas direções separadamente. Testes UDP podem relatar jitter e perda diretamente, algo que testes TCP ocultam por meio de retransmissão e controle de congestionamento.

A interpretação exige disciplina. Execute o mesmo teste a partir do mesmo endpoint, para o mesmo par, sob carga semelhante, e registre a quantidade de fluxos e a duração. Um único fluxo TCP pode ficar limitado pelo tempo de ida e volta e pelo tamanho da janela em um caminho longo, mesmo quando ainda existe capacidade. Vários fluxos paralelos conseguem preencher o caminho e mostrar a capacidade com mais clareza. Compare cabeado contra Wi-Fi a partir do mesmo cliente. Compare testes na LAN contra testes na internet. Mude uma variável por vez e anote o resultado no chamado para que o próximo técnico consiga reproduzi-lo.

## Como funciona na prática

Você suspeita do enlace de acesso da clínica. Execute um teste cabeado com Iperf entre o PC da clínica e um servidor local e depois repita em direção a um par na filial.

```
On the test server
iperf3 -s

On the clinic PC to the local server for 10 seconds
iperf3 -c 192.168.10.25 -t 10

Reverse direction test
iperf3 -c 192.168.10.25 -t 10 -R
```

Um resultado próximo de 940 Mbit/s até o servidor local comprova que o caminho cabeado da LAN consegue transportar tráfego gigabit após a sobrecarga normal. Um resultado de 60 Mbit/s até o par da filial com o teste reverso próximo de 300 Mbit/s aponta para um caminho assimétrico ou um segmento restrito em uma direção. Um teste de velocidade no navegador não fornece essa evidência direcional e específica de par. Se o Iperf na LAN for rápido e os testes na internet forem lentos, escale com evidências sobre o caminho do provedor. Se ambos forem lentos a partir de um PC, mas rápidos a partir de outro, investigue esse endpoint, seu cabo, a velocidade negociada da interface e o tráfego local em segundo plano.

| Métrica | O que descreve | Unidade | Ferramenta típica |
| --- | --- | --- | --- |
| Largura de banda | Capacidade máxima de um enlace | bit/s | Especificação da interface |
| Throughput | Taxa de transferência alcançada | bit/s | Iperf, cronômetro de cópia de arquivo |
| Latência | Tempo de viagem ida ou ida e volta | ms | Ping |
| Jitter | Variação no atraso | ms | Iperf UDP, ferramentas de voz |
| Perda de pacotes | Parcela de pacotes não entregues | porcentagem | Ping, Iperf UDP |

## Armadilhas comuns

- Relatar a velocidade do enlace como velocidade alcançada quando uma transferência claramente roda mais devagar.
- Comparar MB por segundo com Mbit por segundo sem fazer a conversão por oito.
- Culpar a largura de banda por voz picotada quando jitter e perda são os defeitos reais.
- Confiar em um único teste de velocidade no navegador até um servidor distante como prova sobre uma aplicação local.
- Alterar servidor de teste, quantidade de fluxos e dispositivo ao mesmo tempo, o que torna os resultados incomparáveis.

## Foco no exame

- Largura de banda é capacidade, throughput é taxa alcançada e goodput conta apenas dados úteis.
- Latência é tempo, jitter é variação no tempo e perda são pacotes ausentes.
- O tempo de ida e volta do ping não é latência unidirecional.
- O Iperf testa um par e uma direção escolhidos, ao contrário de um teste de velocidade genérico no navegador.
- Fluxos paralelos e duração do teste devem ser registrados para uma comparação justa.

## Resumo

- A capacidade estabelece um teto, a taxa alcançada fica abaixo dele e a capacidade de resposta é medida em tempo.
- Converta bytes para bits multiplicando por oito antes de comparar taxas.
- Jitter e perda prejudicam voz e trabalho interativo mesmo quando o throughput parece forte.
- O Iperf pode isolar caminhos de LAN, filial e internet com configurações repetíveis.
- Anote no chamado o par de teste, a direção, os fluxos e a duração.
