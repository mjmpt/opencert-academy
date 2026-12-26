---
id: ccst-l-4.1
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-4.1
lang: pt-br
title: Interpretação das luzes de status de dispositivos Cisco
summary: Identifique cores e padrões das luzes de status em dispositivos Cisco e explique quando cada indicação deve ser reportada a um engenheiro.
origin: ai-draft
sources:
- url: https://man7.org/linux/man-pages/man8/ip.8.html
  title: ip(8) Linux manual page
  checked: 2026-12-09
  expect:
  - network devices
  - routing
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
Um engenheiro telefona para um contato no local e faz uma pergunta simples: descreva as luzes no switch sem abrir o armário. O contato relata uma luz verde, uma luz âmbar piscando e uma porta apagada ao lado de um PC ocupado. Em um minuto as possibilidades se reduzem a um dispositivo saudável com falha em uma porta, um dispositivo inicializando ou um stack com falha. As luzes de status são a linguagem do painel frontal do hardware de rede. A equipe de nível inicial só repassa evidências úteis para cima quando cor, padrão e temporização são descritos com precisão. Relatos vagos desperdiçam a visita do engenheiro que luzes precisas teriam direcionado.
:::

## O que você precisa saber

### Indicadores de sistema, energia e stack

Switches e roteadores Cisco usam diodos emissores de luz cujos significados dependem da família do modelo. Rótulos comuns de switch incluem PWR para energia, SYS ou SYSTEM para saúde do sistema, MODE para seleção de modo das portas, STACK para participação no stack e MASTER para liderança do stack. Uma luz de sistema verde contínua geralmente significa que o dispositivo passou no autoteste de inicialização e executa seu software operacional. Âmbar durante a inicialização é normal enquanto os testes rodam. Âmbar contínuo, vermelho em algumas famílias ou ausência de luz após a alimentação ser aplicada sinaliza uma falha que merece escalonamento com o rótulo exato informado.

Indicações de energia separam hardware morto de configuração morta. Nenhuma luz de energia significa verificar a alimentação, a tomada, o encaixe da fonte de energia e o disjuntor antes de mexer em configurações. Um indicador de energia aceso com um indicador de sistema apagado aponta para dentro do dispositivo, no estado de inicialização ou hardware. Modelos com fonte de energia redundante iluminam cada fonte separadamente. Fontes modulares podem ser reencaixadas por equipe treinada apenas onde o procedimento do fabricante permitir. Fotografias dos rótulos superam a memória de cores nos chamados porque famílias de modelos reutilizam cores com significados diferentes.

Luzes de stack importam em instalações com switches empilhados. Membros do stack encadeiam-se por cabos de empilhamento, elegem um master e atuam como um único switch lógico. Um padrão de luz de stack mostrando um membro isolado do anel alerta para um cabo de stack rompido ou uma unidade removida. Cabear um stack como um anel físico preserva o serviço quando um cabo falha. A equipe de atendimento nunca deve desconectar cabos de stack para arrumar um rack sem o registro de mudança que explica a topologia.

### Indicadores de enlace e atividade das portas

Luzes de porta informam estado de enlace, atividade, velocidade, duplex ou fornecimento de PoE dependendo do botão MODE ou do projeto do modelo. Verde contínuo comumente significa enlace ativo. Verde piscando significa atividade de tráfego. Âmbar contínuo em uma porta frequentemente significa uma falha, como estado de porta desabilitada por erro (err-disabled), negociação com falha ou porta administrativamente desligada em alguns projetos. Âmbar piscando pode significar que existe um enlace com erros ou uma porta em estado de aprendizado ou bloqueio de spanning tree em portas de acesso. Nenhuma luz em uma porta ocupada significa nenhum enlace físico, cabo morto, porta desabilitada ou par desligado.

Indicações de velocidade variam. Alguns dispositivos acendem um diodo por porta para enlace e atividade, outros codificam taxas de 10, 100, 1000 ou superiores por cor ou padrão de piscada, e modelos gerenciados expõem a velocidade pelo botão MODE ou interface de gerenciamento. Não memorize uma imagem de um único fabricante como lei universal. Leia a legenda impressa ao lado das luzes ou na documentação do modelo. Questões de exame usam os padrões comuns: verde contínuo enlace ativo, verde piscando atividade, âmbar falha e apagado sem enlace. Respostas que inventam significados de cores além da legenda perdem pontos.

Indicadores de PoE em portas com fornecimento de energia mostram se um telefone, câmera ou access point recebe energia. Uma luz de PoE apagada ao lado de um telefone morto mais uma luz de enlace apagada concentra as verificações nos pares do cabo, no orçamento de PoE do switch e no estado de energia da porta. Uma luz de PoE acesa sem enlace direciona a suspeita para o cabo do telefone além dos primeiros metros ou para o próprio telefone. As evidências do painel frontal ordenam a visita: energia, enlace, atividade e, depois, solicitações de configuração ao engenheiro remoto.

### Reportando luzes para que um engenheiro possa agir

Relatos úteis de luzes informam o dispositivo, o rótulo, a cor e o padrão em palavras: contínuo, piscando devagar, piscando rápido ou apagado. Acrescente a temporização. O âmbar estava presente ao ligar e desapareceu em dois minutos como a inicialização exige, ou persiste vinte minutos depois. Acrescente o contexto ao redor: quais portas vizinhas parecem normais, se o dispositivo da mesa atrás da porta tem energia e se o cabo está encaixado nas duas pontas. Uma fotografia tirada de frente, com rótulos legíveis, supera qualquer descrição verbal e pertence ao chamado.

Limites de segurança vêm antes da curiosidade. As luzes de status podem ser lidas por aberturas e visores de porta sem abrir equipamentos energizados. Nunca se deve olhar diretamente para dentro de portas ópticas a laser. Ventiladores danificados, cheiro de queimado, capacitores estufados e disparos repetidos de disjuntor interrompem a visita e exigem escalonamento imediato. Tarefas de nível inicial incluem observação e relato, não reparo em nível de placa. A expressão de exame "mediante instrução de um engenheiro" reflete esse limite: observe com precisão, repasse exatamente e não altere nada sem orientação.

A lógica de cenários trabalhados liga as luzes às camadas. Luz de enlace acesa com atividade piscando e usuário ainda offline move a falha acima da camada física. Luz de enlace apagada no switch e no dispositivo exclui ajustes de IP até que o caminho seja restaurado. Sistema em âmbar persistindo após a conclusão da inicialização escala o estado do hardware. Porta em âmbar após um comando de shutdown de um engenheiro confirma estado administrativo em vez de dano no cabo. Cada padrão responde a uma primeira pergunta diferente, motivo pelo qual a leitura de luzes rende pontos em cenários.

## Como funciona na prática

Um contato no local fotografa o painel frontal do switch. Clientes relatam uma mesa fora do ar. O engenheiro pede os rótulos PWR, SYS e da porta afetada nessa ordem.

```
Padrão de leitura do painel frontal
PWR verde fixo: alimentação presente
SYS verde fixo: inicialização concluída, sistema saudável
Porta 12 verde fixo: link ativo com o PC da mesa
Porta 13 apagada: sem link no switch
PC da mesa na porta 13 mostra ícone de cabo desconectado
Ação: verificar encaixe do patch cord, depois espelho de parede, depois cabo interno
```

Energia mais sistema em verde liberam o dispositivo em si. A porta 12 verde comprova a operação do switch para um vizinho. A porta 13 apagada nas duas pontas localiza a falha no caminho da porta: patch cord, tomada de parede, cabeamento horizontal ou manobra no patch panel. Nenhum comando IP corrige um enlace apagado. Segue um teste de substituição do patch cord. Se o enlace voltar, o cabo antigo é ensacado e etiquetado. Se permanecer apagado, o lance é testado e a configuração da porta do switch é verificada com o engenheiro.

| Indicador | Significado comum contínuo | Significado comum piscando | Primeira resposta |
| --- | --- | --- | --- |
| PWR | Alimentação presente | Varia conforme o modelo | Verificar alimentação se apagado |
| SYS verde | Inicialização concluída, saudável | Inicialização em curso em alguns modelos | Aguardar inicialização se ligado há pouco |
| Porta verde | Enlace ativo | Atividade de tráfego | Testar acima da camada 1 se usuário offline |
| Porta âmbar | Estado de falha ou bloqueio | Erros ou estado de aprendizado | Reportar rótulo e padrão |
| Porta apagada | Sem enlace | Não aplicável | Verificar cabo e energia do par |

:::predict Os indicadores PWR e SYS do switch estão verdes e acesos, e a porta 12 pisca em verde, mas o aplicativo do usuário continua atingindo o tempo limite. Em que a próxima verificação deve se concentrar?
A porta tem link e atividade. Registre o erro do aplicativo e teste o caminho acima do link físico.
:::
```oca-lab
{
  "id": "ccst-41-light-review",
  "type": "branch",
  "title": "Leia os indicadores do switch",
  "start": "power",
  "nodes": {
    "power": {
      "prompt": "Após a inicialização, PWR está verde e SYS está verde, mas a porta da mesa está apagada tanto no switch quanto no PC. O que o contato local deve informar primeiro?",
      "choices": [
        {
          "label": "Informe a identificação da porta e verifique se o cabo de conexão está bem encaixado nas duas pontas.",
          "verdict": "best",
          "outcome": "O dispositivo parece estar funcionando, e o trecho do link apagado está isolado para verificação.",
          "explain": "Uma porta apagada indica ausência de link. A identificação exata e o estado do cabo orientam a próxima verificação física.",
          "next": "timing"
        },
        {
          "label": "Altere as configurações de endereço e gateway do PC.",
          "verdict": "avoid",
          "outcome": "O link continua inativo, e alterar o endereço acrescenta fatores sem relação com o problema.",
          "explain": "Alterar as configurações de endereço não restabelece um link físico apagado nas duas pontas."
        }
      ]
    },
    "timing": {
      "prompt": "O indicador SYS estava âmbar durante a inicialização e agora está verde e aceso. O que deve constar no chamado?",
      "choices": [
        {
          "label": "Informe que há uma falha contínua no sistema com base apenas na cor durante a inicialização.",
          "verdict": "avoid",
          "outcome": "O relato descreve um estado que já não está presente.",
          "explain": "O estado atual, com a luz verde contínua, e o tempo decorrido mudam a interpretação."
        },
        {
          "label": "Registre a luz âmbar durante a inicialização, o estado verde atual e o tempo decorrido.",
          "verdict": "best",
          "outcome": "O engenheiro pode distinguir uma transição normal durante a inicialização de uma indicação persistente.",
          "explain": "Cor, identificação, padrão e horário tornam a observação útil para diferentes modelos."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- Reportar uma cor sem informar o rótulo ao lado da luz.
- Presumir que âmbar sempre significa falha durante os primeiros minutos de inicialização.
- Abrir equipamentos energizados para inspecionar placas.
- Desconectar cabos de stack durante uma arrumação estética.
- Investigar configurações de IP enquanto a porta do switch não mostra enlace.
:::

:::exam-lens Foco no exame
- Verde contínuo geralmente significa enlace ou sistema saudável.
- Verde piscando geralmente significa atividade.
- Âmbar sinaliza estados de falha, bloqueio ou erro conforme a legenda do modelo.
- Porta apagada significa sem enlace até prova em contrário.
- Reporte dispositivo, rótulo, cor, padrão e temporização.
:::

## Resumo

- Painéis frontais comprimem o estado da camada 1 e da inicialização em evidências.
- Fotografias preservam legendas e padrões para os engenheiros.
- Evidência de enlace apagado interrompe especulações de camadas superiores.
- Luzes de stack e PoE estendem a mesma habilidade de leitura.
- A observação permanece dentro dos limites de segurança.
