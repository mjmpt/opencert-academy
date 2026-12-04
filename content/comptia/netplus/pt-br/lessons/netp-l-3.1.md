---
id: netp-l-3.1
exam: netplus
lang: pt-br
title: "Processos organizacionais: documentação, gestão de mudanças e ciclo de vida"
summary: "Os processos que mantêm as redes estáveis: documentação (diagramas, inventários, linhas de base), gestão de mudanças, gestão de configuração, gestão de ativos e ciclo de vida, e políticas como uso aceitável e SLAs."
---

## Cenário

Uma empresa de logística teve uma interrupção de quatro horas na sexta-feira passada. Um engenheiro alterou uma configuração de roteamento no switch core às 15:00 para resolver um problema pequeno, não avisou ninguém, e a mudança derrubou o link com o armazém. Ninguém mais sabia o que tinha mudado, a última configuração salva tinha oito meses, e o diagrama de rede ainda mostrava um firewall que já havia sido substituído. A revisão do incidente pede processos para que isso não se repita. Esta lição trata do lado organizacional da operação de redes.

## O que você precisa saber

### Documentação

Uma boa documentação responde "o que existe, como está conectado e como deve se comportar":

- **Diagramas físicos** mostram dispositivos, racks, trechos de cabo e portas.
- **Diagramas lógicos** mostram VLANs, sub-redes, roteamento, VPNs e zonas de confiança.
- **Visões das Camadas 1, 2 e 3**: muitas equipes mantêm diagramas separados para cabeamento, comutação e roteamento.
- **Diagramas de rack** (elevações) mostram o que fica em cada unidade de rack.
- **Gerenciamento de endereços IP (IPAM)** registra sub-redes, atribuições, reservas e nomes DNS.
- **Inventário de ativos** lista hardware e software com números de série, localizações, responsáveis, garantia e datas de suporte.
- **Linhas de base** registram o comportamento normal: banda, CPU, taxas de erro, latência em diferentes horários. Uma linha de base mostra se os números de hoje são incomuns.
- **Procedimentos operacionais padrão (SOPs)** e **runbooks** descrevem, passo a passo, as tarefas de rotina e de emergência.

### Gestão de mudanças

Um processo de gestão de mudanças torna as alterações planejadas, revisadas e reversíveis:

1. **Solicitação**: o que vai mudar, por quê, quais sistemas, risco, plano de testes e **plano de rollback**.
2. **Revisão e aprovação**: um comitê consultivo de mudanças (CAB) ou um aprovador verifica o risco e o momento. **Mudanças padrão** (baixo risco, pré-aprovadas, repetíveis) dispensam a revisão completa; **mudanças emergenciais** recebem aprovação rápida e revisão depois.
3. **Agendamento**: uma **janela de manutenção** no momento de menor impacto, comunicada aos usuários.
4. **Implementação** seguindo o plano.
5. **Verificação e documentação**: testar, atualizar diagramas e registros, encerrar a mudança.

### Gestão de configuração

A gestão de configuração mantém os dispositivos em um estado conhecido e aprovado:

- **Configurações de referência (golden)** e modelos para cada função de dispositivo.
- **Backups** das configurações em execução após cada mudança (automatizados por uma ferramenta de configuração de rede).
- **Controle de versão** para comparar configurações ao longo do tempo e ver exatamente o que mudou.
- **Detecção de desvio**: alertar quando a configuração de um dispositivo difere da linha de base aprovada.
- A NIST SP 800-128 descreve a gestão de configuração com foco em segurança: planejar, identificar e implementar configurações, controlar mudanças e monitorar.

### Gestão do ciclo de vida

Todo dispositivo tem um ciclo de vida: planejar, comprar, implantar, operar, manter e desativar. Acompanhe as datas de **fim de vida (EOL)** e de **fim de suporte (EOS)** informadas pelos fabricantes, porque dispositivos sem atualizações de segurança viram riscos. Planeje **atualizações de software e de firmware**, teste-as e mantenha um procedimento de descomissionamento que apague configurações e dados antes do descarte.

### Políticas e acordos

| Documento | Finalidade |
|---|---|
| Política de uso aceitável (AUP) | O que os usuários podem e não podem fazer na rede |
| Acordo de nível de serviço (SLA) | Compromissos mensuráveis, como 99,9 % de disponibilidade ou resposta em 4 horas |
| Memorando de entendimento (MOU) | Acordo menos formal entre as partes |
| Acordo de não divulgação (NDA) | Protege informações confidenciais compartilhadas com parceiros |
| Políticas de senha e de acesso remoto | Regras para credenciais e uso de VPN |
| Políticas de retenção de dados e de resposta a incidentes | Por quanto tempo logs e dados são mantidos; como os incidentes são tratados |

### Gestão de incidentes e de problemas

A gestão de mudanças evita algumas interrupções, mas outras continuam acontecendo. Dois processos relacionados tratam delas:

- **Gestão de incidentes** restaura o serviço o mais rápido possível: registrar o incidente, classificar a prioridade por impacto e urgência, trabalhar nele, comunicar-se com os usuários e encerrá-lo.
- **Gestão de problemas** encontra e elimina a **causa raiz**, para que os incidentes deixem de se repetir. Um registro de problema pode continuar aberto depois que o incidente foi encerrado, até que a causa subjacente (um bug de firmware, uma falha de projeto) seja corrigida.

Incidentes muitas vezes revelam documentação ausente ou mudanças que não constam no registro. Uma **revisão pós-incidente** pergunta o que aconteceu, por quê, como foi detectado, como foi resolvido e o que vai impedir a repetição, sem culpar indivíduos, para que as pessoas relatem os fatos com honestidade.

### Endurecimento e linhas de base de segurança

Uma **linha de base de segurança** é o conjunto mínimo de configurações que todo dispositivo de um tipo deve ter: serviços não usados desabilitados, protocolos de gerenciamento seguros, registro de logs em um servidor central, texto de aviso, configurações de senha e AAA. As ferramentas de gestão de configuração comparam cada dispositivo com a sua linha de base e informam as diferenças, transformando a política em algo que pode ser verificado todos os dias.

## Como funciona na prática

A empresa adota um processo leve:

1. **Solicitações de mudança** no sistema de chamados, com campos obrigatórios: descrição, dispositivos, risco (baixo, médio, alto), passos de teste, passos de rollback, janela e aprovador.
2. **CAB semanal** de 30 minutos para mudanças de risco médio e alto; mudanças padrão (adicionar uma VLAN a uma porta de acesso, por exemplo) são pré-aprovadas.
3. **Janelas de manutenção**: terça e quinta, das 21:00 às 23:00, para mudanças na rede de produção.
4. **Backups de configuração**: uma ferramenta acessa cada switch, roteador e firewall todas as noites e após cada mudança, armazena as configurações em controle de versão e envia um diff:

```
--- core-sw1 2026-11-20
+++ core-sw1 2026-11-21
 router ospf 1
- network 10.20.0.0 0.0.255.255 area 0
+ network 10.20.0.0 0.0.0.255 area 0
```

O erro de sexta-feira teria aparecido como este diff de uma linha em poucos minutos, e o rollback teria levado um único comando.

5. **Responsável pela documentação** em cada site, com diagramas revisados trimestralmente e após cada grande mudança.
6. **Linhas de base**: o monitoramento guarda 90 dias de utilização e latência das interfaces, então a pergunta "está lento?" tem um número para comparar.

## Armadilhas comuns

- **Mudanças sem plano de rollback.** Quando algo quebra, as pessoas improvisam sob pressão. Escreva o rollback primeiro.
- **Diagramas que nunca são atualizados.** Documentação errada é pior do que nenhuma. Faça da atualização parte do encerramento de uma mudança.
- **Sem backups de configuração.** Reconstruir de memória leva horas. Faça backup automático.
- **Mudanças emergenciais sem revisão depois.** A mesma emergência se repete. Revise toda mudança emergencial.
- **Ignorar datas de fim de suporte.** Dispositivos sem correções permanecem na rede por anos. Acompanhe e planeje as substituições.
- **Sem linha de base.** Você não consegue distinguir o normal do anormal. Colete dados de desempenho continuamente.
- **Processos tão pesados que as pessoas os evitam.** Se uma mudança trivial precisa de uma semana de aprovações, os engenheiros começam a fazer mudanças por fora. Mantenha as mudanças padrão pré-aprovadas e rápidas, e gaste o tempo de revisão apenas com mudanças arriscadas.

## Foco do exame

- Identificar tipos de documentação: diagramas físicos e lógicos, diagramas de rack, IPAM, inventários, linhas de base, SOPs.
- Explicar as etapas da gestão de mudanças, as aprovações, as janelas de manutenção e o rollback.
- Explicar a gestão de configuração, as configurações de referência, os backups e o desvio.
- Descrever a gestão do ciclo de vida (EOL, EOS, atualizações, descomissionamento) e políticas como AUP, SLA, MOU e NDA.

## Resumo

- A documentação registra o que existe, como se conecta e como é o normal.
- A gestão de mudanças torna as alterações planejadas, aprovadas, agendadas e reversíveis.
- A gestão de configuração mantém os dispositivos em um estado aprovado, com backup e versionado.
- A gestão do ciclo de vida acompanha os dispositivos desde a compra até o descarte seguro.
- Políticas e acordos definem regras e compromissos mensuráveis.
