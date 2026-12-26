---
id: ccst-l-3.1
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-3.1
lang: pt-br
title: Cabos e conectores de LAN
summary: Identifique cabeamento de fibra, par trançado de cobre e coaxial, além de conectores RJ-45, RJ-11 e tipos comuns de conectores de fibra
  usados em redes locais.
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
Uma reforma de sala de aula deixa uma caixa de cabos misturados sobre a mesa. Algumas pontas travam em portas de notebook com oito contatos de mola. Alguns plugues mais finos encaixam apenas nas antigas tomadas de telefone na parede. Alguns cabos grossos com colares tipo baioneta ficam ao lado de cordões de fibra amarelos com pequenos conectores quadrados nas pontas. Os alunos precisam separar Ethernet de cobre, fiação telefônica, cabeamento coaxial de televisão e fibra óptica pelo visual antes que qualquer diagnóstico comece. Identificar cabos é uma habilidade física. O cabo errado na mão certa gera falhas que parecem exatamente falhas de rede, desde enlace inativo até tráfego em apenas um sentido.
:::

## O que você precisa saber

### Cobre de par trançado e RJ-45

O par trançado não blindado, UTP, domina a Ethernet de escritório. Quatro pares trançados transportam sinais diferenciais que cancelam interferências. Categorias como Cat5e, Cat6 e Cat6A indicam desempenho crescente de largura de banda e diafonia, com o Cat5e comumente transportando gigabit Ethernet e categorias superiores suportando enlaces curtos mais rápidos. O par trançado blindado, STP, adiciona blindagem em folha metálica ou malha para espaços eletricamente ruidosos, com custo mais alto e exigências mais rígidas de aterramento. Cordões de manobra (patch cords) usam condutores flexíveis (stranded) para suportar dobras. Condutores sólidos pertencem ao cabeamento horizontal permanente terminado em tomadas de parede e patch panels.

O conector de um patch cord Ethernet é comumente chamado de RJ-45, um plugue modular de oito posições com oito contatos. Padrões modernos de gigabit Ethernet e superiores usam todos os quatro pares. Sinalizações mais antigas de 10 e 100 Mbit/s usavam dois pares, razão pela qual um par danificado pode manter um enlace em velocidade reduzida em vez de falhar completamente em alguns casos. As tomadas são ligadas conforme o padrão de pinagem T568A ou T568B. A consistência da ordem das cores importa mais do que a escolha entre os dois padrões, desde que todo o enlace siga um único padrão de ponta a ponta em um cabo direto.

A escolha do cabo segue a distância e o ambiente. A Ethernet baseada em padrões sobre par trançado suporta 100 metros de canal para velocidades comuns, incluindo os patch cords nas duas pontas. Lances além dessa distância exigem switches, fibra ou enlaces sem fio. Raio de curvatura, tração e terminações afetam o desempenho de forma invisível. Um cabo dobrado bruscamente ou esmagado pode negociar uma velocidade baixa ou cair de forma intermitente sob carga. Substituir um patch cord suspeito logo no início é um diagnóstico barato em comparação com horas de análise de protocolos.

### Fiação telefônica, coaxial e fibra aparecem nos mesmos prédios

RJ-11 é um conector modular menor usado em aparelhos telefônicos e linhas analógicas, comumente com quatro ou seis posições. Um plugue RJ-11 pode encaixar fisicamente em uma tomada estilo RJ-45 em alguns equipamentos, criando uma armadilha clássica: o plugue assenta, os pinos ficam desalinhados com os pares esperados e o enlace falha, ou a linha telefônica compromete as suposições sobre a porta. Etiquetas nas portas e verificações com testador evitam o erro. Nunca force um plugue telefônico em uma tomada de dados para testar um palpite.

O cabo coaxial transporta sinal em um condutor central envolvido por dielétrico, blindagem e capa externa. Ethernet thicknet e thinnet são peças de museu, enquanto o coaxial continua comum em televisão a cabo, algumas redes de banda larga e enlaces de rádio com conectores F rosqueáveis. Famílias de impedância coaxial como 50 ohms e 75 ohms atendem a sistemas diferentes. Um lance coaxial de televisão não substitui um cabo Ethernet, apesar do formato redondo parecido.

A fibra transporta pulsos de luz por filamentos de vidro ou plástico e ignora interferências elétricas e laços de terra. A fibra multimodo usa um núcleo mais largo, geralmente com múltiplas fontes de luz em LEDs, e atende a lances mais curtos dentro de prédios. A fibra monomodo usa um núcleo estreito com fontes a laser e atende a lances longos em campus e provedores. Os conectores de fibra incluem plugues de fator de forma pequeno LC comuns em equipamentos modernos, plugues quadrados SC, plugues baioneta ST em instalações multimodo mais antigas e conectores multifibra MPO para sistemas paralelos. Pontas de fibra sujas causam perdas que nenhuma alteração de configuração resolve.

### Cabo direto, raciocínio de crossover e testes

Cabos diretos (straight-through) conectam o pino 1 ao pino 1 até o pino 8 ao pino 8 e servem para enlaces entre host e switch. Cabos cruzados (crossover) invertem os pares de transmissão e recepção e historicamente ligavam dois dispositivos semelhantes diretamente. Interfaces modernas com auto MDIX detectam o tipo de cabo conectado e se ajustam, de modo que um único cabo direto costuma atender a todos os casos. Questões de exame com formulação mais antiga ainda cobram a regra clássica: dispositivos iguais antes exigiam cabo crossover, enquanto dispositivos diferentes usavam cabo direto. Responda conforme a regra implícita na época do cenário e considere o auto MDIX em contextos modernos.

A polaridade importa nos pares de fibra. A transmissão deve encontrar a recepção na outra ponta. Cordões de fibra duplex são identificados e frequentemente presos por clipe para que qualquer inversão seja intencional. Um enlace apagado nas duas pontas pode simplesmente estar com os filamentos de transmissão e recepção invertidos em um patch panel. Enlaces de cobre mostram negociação de velocidade e duplex como primeira evidência. Enlaces de fibra exigem medição do nível de luz com testadores adequados operados por equipe treinada. Limpeza e inspeção antes da medição evitam perder tempo com perdas causadas por oleosidade dos dedos na face do conector.

A etiquetagem de cabos é uma habilidade de suporte disfarçada de organização. Etiquete ambas as pontas, registre os números de porta do patch panel e do switch e fotografe racks desorganizados antes de mexer neles. Muitas indisponibilidades em salas de aula vêm de um cabo movido durante a limpeza. Uma verificação de etiquetas de cinco minutos supera uma caça a configurações de cinco horas. Quando a troca de um cabo resolve uma falha, guarde o cabo suspeito ensacado e etiquetado para que o padrão de defeito possa ser estudado em vez de sumir em uma gaveta.

## Como funciona na prática

Separe os cabos por conector e teste o lance Ethernet pela velocidade negociada. A velocidade da interface cai de gigabit para 100 Mbit/s quando um par está danificado em sinalizações mais antigas, uma pista explicada abaixo dos comandos.

```
Verificar velocidade negociada no Windows
netsh interface show interface

Verificar link no Linux
ip link show
cat /sys/class/net/eth0/speed

Notas para identificar cabos
RJ-45: oito contatos, conector mais largo
RJ-11: quatro ou seis contatos, conector mais estreito
Fibra LC: conector pequeno com trava quadrada
Fibra SC: conector quadrado maior
```

A saída do `ip link` inclui o estado do enlace e frequentemente detalhes negociados na linha do terminal. O arquivo `speed` no sysfs informa diretamente a taxa negociada em sistemas Linux que o expõem. Uma queda de 1000 para 100 em uma porta gigabit conhecida aponta para dano em um par, terminação ruim ou cabo limitado a categorias mais antigas. Cabos de fibra são separados pelo formato do conector antes de qualquer decisão de pareamento. O veredito da camada física vem primeiro porque toda camada superior herda seus defeitos.

| Meio ou conector | Característica de identificação | Uso comum | Ponto de atenção |
| --- | --- | --- | --- |
| Patch cord UTP com RJ-45 | Plugue largo, oito contatos | Ethernet de host para switch | Dano em par reduz a velocidade |
| Plugue RJ-11 | Plugue modular mais estreito | Linhas de aparelho telefônico | Encaixa incorretamente em algumas tomadas de dados |
| Coaxial com conector F | Cabo redondo, colar rosqueável | Rede de televisão a cabo | Famílias de impedância diferem |
| Fibra multimodo LC ou SC | Capa frequentemente de cor clara | Backbone interno do prédio | Correspondência de modo e conector |
| Fibra monomodo | Núcleo estreito, capa frequentemente amarela | Enlaces de campus e provedores | Exige equipamento padrão laser |

:::predict Evidência: o cabo da sala de aula encaixa em uma tomada de dados, mas o dispositivo final indica que o link está inativo. O cabo tem um conector modular estreito, semelhante ao de telefone. Qual é a próxima verificação mais segura?
Leia as identificações da porta e do cabo e, em seguida, use um testador de cabos adequado ou um cabo de conexão Ethernet correto e conhecido como funcional. O encaixe físico do conector não comprova que os contatos correspondem aos pares Ethernet. Não force nem reutilize o cabo telefônico na porta de dados. Se um cabo conhecido como funcional restabelecer o link, registre o problema e retire o cabo incompatível. Caso contrário, continue verificando o estado da porta e o restante do caminho físico.
:::
```oca-lab
{
  "id": "ccst-31-cable-triage-v1",
  "type": "branch",
  "title": "Rastreie a falha do link na sala de aula",
  "start": "inspect",
  "nodes": {
    "inspect": {
      "prompt": "Um dispositivo final na sala de aula está sem link, e o cabo instalado tem um conector de telefone. Qual é a primeira ação segura?",
      "choices": [
        {
          "label": "Confira as identificações e teste com o cabo Ethernet correto.",
          "verdict": "best",
          "outcome": "O técnico consegue identificar com segurança um cabo incompatível.",
          "explain": "O encaixe físico, por si só, não confirma a fiação Ethernet correta.",
          "next": "result"
        },
        {
          "label": "Empurre o conector com mais força até travar na tomada.",
          "verdict": "avoid",
          "outcome": "A porta ou o conector pode ser danificado.",
          "explain": "Forçar o conector não corrige a incompatibilidade."
        }
      ]
    },
    "result": {
      "prompt": "Um cabo de conexão Ethernet conhecido como funcional restabeleceu o link. O que deve constar no chamado?",
      "choices": [
        {
          "label": "Registre que o cabo era incompatível e substitua-o pelo cabo correto.",
          "verdict": "best",
          "outcome": "A causa física foi documentada e corrigida.",
          "explain": "A substituição bem-sucedida associa o sintoma ao cabo original."
        },
        {
          "label": "Troque o switch porque o link original estava inativo.",
          "verdict": "avoid",
          "outcome": "O equipamento de comutação pode ser trocado sem que haja uma causa identificada.",
          "explain": "O cabo conhecido como funcional restabeleceu o link, identificando o cabo original como problema."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- Forçar um plugue telefônico RJ-11 em uma tomada de dados só porque ele encaixa.
- Presumir que um enlace gigabit de quatro pares opera em velocidade máxima com um par danificado.
- Ultrapassar 100 metros de par trançado sem um dispositivo ativo ou fibra.
- Misturar fibra monomodo com equipamento multimodo em qualquer uma das pontas.
- Tocar as faces dos conectores de fibra e depois culpar a outra ponta pela perda de sinal.
:::

:::exam-lens Foco no exame
- RJ-45 atende a patch cords Ethernet com oito contatos.
- RJ-11 atende a linhas telefônicas e deve ficar fora das tomadas de dados.
- Coaxial atende a redes de televisão e rádio, não a pontos Ethernet modernos.
- Multimodo atende a lances curtos. Monomodo atende a lances longos.
- Cabo direto serve para host para switch. Auto MDIX trata os antigos casos de crossover.
:::

## Resumo

- Identifique o meio pelo conector antes de depurar protocolos.
- Categoria e comprimento definem a capacidade do par trançado.
- Polaridade e limpeza da fibra definem a saúde do enlace óptico.
- Etiquetas e registros de portas transformam falhas de cabo em correções rápidas.
- A velocidade negociada é evidência da camada física.
