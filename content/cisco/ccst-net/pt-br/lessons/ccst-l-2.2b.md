---
id: ccst-l-2.2b
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-2.2
lang: pt-br
title: 'Oficina de sub-redes: dimensionamento, divisão e verificação'
summary: Pratique dimensionamento de sub-redes, divisão, atribuições de comprimento variável e verificação para redes IPv4 sem calculadora.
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
- url: https://man7.org/linux/man-pages/man8/ip-address.8.html
  title: ip-address(8) Linux manual page
  checked: 2026-12-09
  expect:
  - protocol address management
  - ip address command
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
Uma empresa com quatro unidades precisa de planos de endereçamento antes da chegada dos roteadores. A matriz precisa de 180 hosts. Cada filial precisa de 50 hosts. Impressoras precisam de intervalos estáveis. Enlaces de roteador precisam de sub-redes minúsculas. A reunião de projeto produz um quadro branco cheio de números e três opiniões sobre cada fronteira. Uma oficina metódica resolve a discussão com tamanhos de bloco, contagens de hosts e tabelas de rede escritas. Itens de sub-rede no exame são a mesma oficina comprimida em questões isoladas. A fluência vem de repetir um único procedimento verificado até que as fronteiras fiquem visíveis de relance.
:::

## O que você precisa saber

### Dimensionamento de sub-redes a partir de requisitos de hosts

Comece pelo maior requisito. Precisa de 180 hosts utilizáveis mais folga para gateway e infraestrutura. Some mentalmente rede e broadcast à contagem: 182 endereços no mínimo. Sete bits de host fornecem 128 endereços totais, poucos demais. Oito bits de host fornecem 256 totais e 254 utilizáveis, escrito como /24. A matriz portanto recebe um /24. Cada filial precisa de 50 hosts utilizáveis. Seis bits de host fornecem 64 totais e 62 utilizáveis, escrito como /26. Um /27 fornece apenas 30 utilizáveis e falha no requisito apesar de parecer próximo no papel. Enlaces de roteador precisam de 2 hosts utilizáveis. Dois bits de host fornecem 4 totais e 2 utilizáveis, escrito como /30, a menos que um padrão de fabricante reserve enlaces ponto a ponto /31 por acordo de projeto.

Margem de crescimento faz parte do requisito. Uma filial com 50 hosts hoje que contrata agressivamente pode estourar um /26 em um ano, forçando renumeração em meio à dor da expansão. Projetistas experientes perguntam sobre planos de contratação e adicionam um degrau de tamanho onde o espaço de endereços é abundante. O espaço privado é abundante nos blocos RFC 1918, portanto gastar um bloco /24 em uma filial em crescimento sai mais barato do que renumerar durante o crescimento. A escassez de espaço público inverte esse cálculo. Registre as premissas no plano para que futuras equipes consigam auditar a intenção.

A alocação de blocos de endereço a partir de uma rede pai deve respeitar fronteiras. A partir de 192.168.0.0/22, que abrange quatro blocos de tamanho /24 no terceiro octeto com máscara 255.255.252.0, aloque 192.168.0.0/24 para a matriz, 192.168.1.0/26 e blocos /26 irmãos para as filiais, e reserve o espaço restante para crescimento e enlaces. Alocações sobrepostas são erros de projeto que depois se tornam incidentes de roteamento. Uma tabela de alocação escrita com bloco pai, prefixo, rede, broadcast, intervalo utilizável, gateway e finalidade evita discussões sobre sobreposição.

### Divisão e projeto de comprimento variável

Dividir uma rede em filhas iguais toma emprestado bits de host para criar sub-redes. Dividir 192.168.10.0/24 em quatro redes /26 usa dois bits emprestados e produz as redes .0, .64, .128 e .192 com 62 hosts utilizáveis cada. Dividir em oito redes /27 usa três bits emprestados. Questões de exame informam a quantidade de filhas ou o tamanho da filha e esperam aritmética de bits emprestados mais a listagem de fronteiras. Filhas desiguais exigem mascaramento de sub-rede de comprimento variável (VLSM), no qual sub-redes maiores são alocadas primeiro em fronteiras alinhadas e sub-redes menores preenchem as lacunas restantes sem sobreposição.

A ordem de alocação no VLSM importa. Aloque primeiro o maior requisito. Posicione cada bloco na próxima fronteira alinhada para o seu tamanho. Registre os endereços de broadcast para comprovar as lacunas. Exemplo a partir de 10.20.0.0/24: vendas precisa de 100 hosts e pega 10.20.0.0/25 com utilizáveis de .1 a .126. Suporte precisa de 50 hosts e pega 10.20.0.128/26 com utilizáveis de .129 a .190. Um grupo de impressoras precisa de 20 hosts e pega 10.20.0.192/27 com utilizáveis de .193 a .222. Um enlace de roteador pega 10.20.0.224/30 com utilizáveis .225 e .226. O espaço restante de .228 a .255 fica reservado. Toda fronteira se alinha ao tamanho do seu bloco, o que verifica o plano visualmente.

Super-redes ou agregação caminham na direção oposta. Blocos iguais adjacentes e alinhados podem ser sumarizados em um prefixo maior para tabelas de rotas, como quatro redes /26 de filiais dentro de um resumo /24 em direção à matriz. Sumários devem cobrir todas as filhas e nenhum espaço estranho, ou o tráfego para endereços não relacionados segue o sumário para um buraco negro. Projetos internos sumarizam nas fronteiras de site. Anúncios externos sumarizam nas bordas de provedor sob política de endereçamento. Itens de nível inicial testam principalmente o reconhecimento de que sumários exigem blocos irmãos alinhados e completos.

### Rotinas de verificação que capturam erros de fronteira

Verifique cada alocação com quatro checagens. O endereço de rede equivale aos bits de host em zero. O endereço de broadcast equivale aos bits de host em um. O primeiro utilizável sucede a rede em um. O último utilizável antecede o broadcast em um. Verifique o alinhamento dividindo o valor do octeto variável pelo tamanho do bloco e confirmando um quociente inteiro. Verifique sobreposição ordenando as redes numericamente e confirmando que cada broadcast termina antes de a próxima rede começar. Verifique se endereços de gateway ficam dentro de intervalos utilizáveis. Verifique se pools DHCP excluem dispositivos de rede e blocos reservados de infraestrutura.

Padrões de treino constroem velocidade. Converta máscara em prefixo contando bits 1 nos octetos. Converta prefixo em quantidade de hosts subtraindo de 32. Calcule o tamanho do bloco como 256 menos a máscara do octeto interessante. Liste redes em um intervalo avançando pelo tamanho do bloco. Decida local versus remoto para pares de endereços aplicando a máscara a ambos e comparando os resultados de rede. Cada treino responde a uma família de enunciados de exame. Exemplos resolvidos em chamados constroem os mesmos reflexos sob pressão real.

A documentação é o entregável da oficina. Publique uma tabela por site com bloco pai, alocações, gateways, faixas DHCP, reservas e reservas de crescimento. Marque blocos planejados como reservados para que improvisos futuros não colidam. Revise a tabela após cada alteração. A maioria dos incidentes de endereçamento em produção remonta a alocações não documentadas que pareciam razoáveis localmente. O hábito de oficina de registrar fronteiras por escrito converte sub-redes de pegadinha de exame em segurança operacional.

## Como funciona na prática

Projete o plano da empresa em texto. O bloco pai 192.168.0.0/22 atende todos os sites. Verifique cada alocação por alinhamento e intervalos utilizáveis.

```
Tabela de alocação
Matriz 180 hosts: 192.168.0.0/24 gateway .1 utilizáveis .1 a .254
Filial A 50 hosts: 192.168.1.0/26 gateway .1 utilizáveis .1 a .62
Filial B 50 hosts: 192.168.1.64/26 gateway .65 utilizáveis .65 a .126
Reserva para crescimento da filial C: 192.168.1.128/26 mais 192.168.1.192/26
Links de roteador em blocos 192.168.2.0/30 com incremento de 4
```

O /24 da matriz atende 180 hosts com espaço de crescimento. Os blocos /26 das filiais atendem 50 hosts com 62 utilizáveis cada. O valor 1 no terceiro octeto se divide com tamanho de bloco 64 nas redes .0, .64, .128 e .192, todas alinhadas. Os blocos /30 de roteador avançam de quatro em quatro dentro do terceiro bloco do site. Verificações de sobreposição passam porque os broadcasts ordenados antecedem as redes seguintes. A fronteira pai /22 em múltiplos de quatro no terceiro octeto contém todas as alocações. Uma única tabela responde dimensionamento, divisão e verificação em um só artefato.

| Requisito | Escolha de prefixo | Total e utilizáveis | Regra de fronteira |
| --- | --- | --- | --- |
| 180 hosts | /24 | 256 totais, 254 utilizáveis | Terceiro octeto avança de 1 em 1 |
| 50 hosts | /26 | 64 totais, 62 utilizáveis | Último octeto avança de 64 em 64 |
| 20 hosts | /27 | 32 totais, 30 utilizáveis | Último octeto avança de 32 em 32 |
| 2 hosts enlace de roteador | /30 | 4 totais, 2 utilizáveis | Último octeto avança de 4 em 4 |

:::predict Evidência: a matriz precisa de 180 hosts e cada filial precisa de 50. O bloco proposto para a filial é /27. Essa alocação atende à necessidade informada?
Uma /27 tem 32 endereços no total e, em geral, 30 utilizáveis, portanto não atende a 50 hosts. Aloque pelo menos uma /26 para cada filial, com 64 endereços no total e 62 utilizáveis, e registre o limite da rede, a reserva do gateway e o intervalo DHCP. Mantenha separada a alocação maior da matriz e confira se cada bloco menor está dentro do intervalo principal e não se sobrepõe a outro antes de configurar os roteadores.
:::
```oca-lab
{
  "id": "ccst-22b-branch-plan-v1",
  "type": "branch",
  "title": "Dimensione e aloque a sub-rede da filial",
  "start": "size",
  "nodes": {
    "size": {
      "prompt": "Uma filial precisa atender a 50 hosts. Qual prefixo o plano de endereçamento deve reservar?",
      "choices": [
        {
          "label": "Reserve uma /27 com 30 endereços utilizáveis.",
          "verdict": "avoid",
          "outcome": "A filial não consegue endereçar todos os hosts necessários.",
          "explain": "Uma /27 oferece menos que os 50 endereços utilizáveis solicitados."
        },
        {
          "label": "Reserve uma /26 com 62 endereços utilizáveis.",
          "verdict": "best",
          "outcome": "A quantidade de hosts informada cabe, com espaço para o gateway.",
          "explain": "Uma /26 tem 64 endereços no total e, em geral, 62 utilizáveis.",
          "next": "boundary"
        }
      ]
    },
    "boundary": {
      "prompt": "A rede principal é 192.168.0.0/22, e há um bloco /26 alinhado e não utilizado em 192.168.1.64. O que o técnico deve verificar antes de registrá-lo?",
      "choices": [
        {
          "label": "Reutilize a rede da matriz porque os dois locais pertencem à mesma empresa.",
          "verdict": "avoid",
          "outcome": "Os locais terão endereços de rede duplicados.",
          "explain": "Locais roteados separados precisam de alocações de sub-rede sem sobreposição."
        },
        {
          "label": "Verifique se o bloco está dentro da rede principal e não se sobrepõe a outra alocação.",
          "verdict": "best",
          "outcome": "A filial recebe uma sub-rede distinta dentro do intervalo aprovado.",
          "explain": "Registrar os limites e verificar sobreposições evita atribuições conflitantes."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- Dimensionar a partir do total de endereços esquecendo a subtração de rede e broadcast.
- Posicionar um bloco /26 em um deslocamento desalinhado como .32 dentro de seu pai.
- Alocar o mesmo intervalo duas vezes para dois departamentos.
- Não reservar espaço de crescimento e precisar renumerar durante a expansão.
- Deixar pools DHCP incluírem endereços de gateway e infraestrutura.
:::

:::exam-lens Foco no exame
- Hosts utilizáveis equivalem a dois elevado aos bits de host menos dois.
- O tamanho do bloco equivale a 256 menos o octeto interessante da máscara.
- Aloque blocos maiores primeiro em projetos VLSM.
- Fronteiras devem se alinhar a múltiplos do tamanho do bloco.
- Sumários exigem blocos irmãos completos e alinhados.
:::

## Resumo

- Tabelas de alocação escritas evitam incidentes de sobreposição.
- Premissas de folga pertencem ao plano.
- Verificações de alinhamento conferem fronteiras visualmente.
- A contenção no prefixo pai audita cada sub-rede filha.
- Exclusões de DHCP protegem a infraestrutura fixa.
