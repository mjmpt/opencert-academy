---
id: ctfl-l-2.3
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-2.3]
lang: pt-br
title: "Teste de manutenção: gatilhos, escopo e análise de impacto"
summary: "Resuma quando e por que o teste de manutenção é executado em sistemas em produção, diferencie os gatilhos de modificação, migração e desativação e aplique análise de impacto para delimitar o esforço de regressão com segurança."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Visão Geral Certified Tester Foundation Level (CTFL) v4.0 (ISTQB)"
    checked: '2026-12-30'
    expect:
      - Testing Throughout the Software Development Lifecycle
      - Waterfall, Agile, DevOps
  - url: https://dora.dev/capabilities/version-control/
    title: "Controle de Versão (DORA)"
    checked: '2026-12-30'
    expect:
      - version control
      - configuration
      - traceability
  - url: https://dora.dev/capabilities/deployment-automation/
    title: "Automação de Implantação (DORA)"
    checked: '2026-12-30'
    expect:
      - deployment automation
      - automated
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Migração de banco legado e desativação na MetroTransit
A MetroTransit mantém seu sistema de bilhetagem eletrônica funcionando 24 horas por dia em 180 estações. Nos próximos seis meses, a equipe enfrenta três eventos operacionais bem distintos: aplicar um patch emergencial para um certificado TLS vencido, migrar o banco central de viagens de um cluster local antigo para um banco gerenciado na nuvem e desativar um portal de relatórios de quiosques de dez anos cujos registros históricos precisam permanecer legíveis por sete anos para atender regras de auditoria pública. Nenhum desses casos é um projeto criado do zero, mas ignorar testes de manutenção direcionados arrisca paralisar as catracas no horário de pico da manhã.
:::

## O que o teste de manutenção cobre (e por que é diferente)

Depois que o software entra em produção, o trabalho de engenharia desloca-se do desenvolvimento inicial para a **manutenção** de sistemas ativos: corrigir defeitos (corretiva), adaptar-se a novos ambientes ou regulamentações (adaptativa), melhorar desempenho ou manutenibilidade (perfectiva) ou desativar com segurança serviços em fim de vida útil. O **teste de manutenção** avalia dois aspectos:

1. **As próprias alterações** (confirmar que um patch, atualização, script de migração ou procedimento de desativação funciona com precisão).
2. **Partes inalteradas do sistema** que podem sofrer efeitos colaterais indesejados (teste de regressão).

Ao contrário de projetos novos, o teste de manutenção frequentemente enfrenta realidades mais restritas: documentação legada incompleta ou desatualizada, ambientes limitados frente ao volume real de dados de produção, exigências severas de disponibilidade e clientes dependendo ativamente do comportamento existente. Portanto, decidir **quanto** testar exige equilibrar o **risco da mudança**, o **tamanho do sistema existente** e o **tamanho da mudança**.

## Os três gatilhos do teste de manutenção

O CTFL v4.0.1 agrupa todos os eventos que iniciam testes de manutenção em **três gatilhos distintos**: **modificações**, **migrações** e **desativações**.

### 1. Modificações

Modificações incluem **melhorias planejadas** (atualizações de recursos baseadas em release), **mudanças corretivas** (correções planejadas de bugs), **mudanças emergenciais** (*hotfixes* urgentes para quedas críticas ou vulnerabilidades ativas de segurança) e **alterações no ambiente operacional** (como patches de segurança do sistema operacional, atualizações de bibliotecas ou rotações de certificados TLS).

Note como o escopo se adapta à urgência: uma melhoria trimestral planejada pode executar ciclos completos de análise, projeto e regressão, enquanto um *hotfix* emergencial de pagamento às 2h da manhã concentra-se em reproduzir/confirmar a correção somada a verificações de fumaça e regressão de alto risco imediatamente, seguidas por validação mais ampla depois caso o tempo tenha sido restrito.

### 2. Migrações

Migrações movem um sistema, banco de dados ou conjunto de dados **de uma plataforma, ambiente ou versão operacional para outra**, por exemplo, transferir o banco de viagens da MetroTransit de um Oracle local para PostgreSQL na nuvem, migrar um cliente desktop para Linux ou atualizar a frota de catracas das estações para uma nova versão de *runtime*.

O teste de migração verifica **ambos** os ambientes e a ponte entre eles:
- **Testes operacionais do novo ambiente** (configuração, conectividade, latência, controles de acesso, failover).
- **Teste do software migrado** na nova plataforma (regressão funcional e não funcional).
- **Teste de conversão e integridade de dados** (contagem de linhas, *checksums*, codificação de caracteres, fusos horários, regras de arredondamento, integridade de chaves estrangeiras e ensaios de rollback ao migrar dados de bases legadas).

### 3. Desativação

Quando uma aplicação ou componente chega ao **fim de vida útil**, descomissioná-lo exige testes cuidadosos em vez de simplesmente desligar um servidor. O teste de desativação verifica:
- **Migração ou arquivamento de dados**: Registros históricos (como os logs de auditoria de sete anos da MetroTransit) são movidos corretamente para armazenamento de arquivo e continuam recuperáveis e legíveis caso reguladores ou auditores os solicitem no futuro.
- **Procedimentos de restauração e recuperação**: As equipes realmente testam recuperar os registros arquivados em vez de presumir que os backups funcionam.
- **Coexistência e segurança na virada**: Durante janelas de transição em que sistemas antigo e novo operam lado a lado, testes verificam se não restam rotinas em segundo plano, webhooks ou fluxos de faturamento gravando no serviço desativado ou deixando integrações pendentes quebradas.

| Gatilho de manutenção | Exemplo na MetroTransit | Foco principal de teste | Principal risco oculto se ignorado |
|---|---|---|---|
| **Modificação** | Patch emergencial de certificado TLS / segurança ou ajuste planejado de zona tarifária | Comportamento alterado + regressão nos fluxos conectados | *Hotfix* quebra retentativas de leitura do cartão ou autenticação silenciosa de API |
| **Migração** | Mover banco de viagens de cluster local para nuvem | Operação na nova plataforma, integridade da conversão de dados, regressão | Tarifas decimais truncadas, deslocamento de fuso horário ou planos de consulta lentos |
| **Desativação** | Desligar portal legado de relatórios de quiosques | Arquivamento de dados, recuperação/restauração para auditoria, virada limpa de dependentes | Arquivos de conformidade ilegíveis ou rotinas de cobrança falhando a jusante |

:::exam-lens Classificando gatilhos de manutenção rapidamente
Associe o gatilho ao **verbo** do cenário:
- *"Corrigiu, atualizou, aplicou hotfix, aprimorou ou atualizou um SO/biblioteca"* -> **Modificação**.
- *"Moveu da Plataforma A para a Plataforma B ou converteu dados para um novo sistema"* -> **Migração**.
- *"Descomissionou, encerrou, desligou ou arquivou uma aplicação em fim de vida"* -> **Desativação**.
:::

## Análise de impacto: decidindo o que testar com segurança

Como mudanças de manutenção afetam sistemas vivos com anos de dependências acumuladas, testar tudo do zero raramente é prático, mas testar *apenas* as linhas alteradas deixa passar chamadores quebrados a jusante. A **análise de impacto** resolve isso avaliando quais partes do software, dados, testes e sistemas conectados podem ser afetadas por uma alteração, *antes* que a equipe feche o escopo e o cronograma de teste.

Na prática, a análise de impacto responde a quatro perguntas concretas:

1. **Quais componentes, APIs, bancos de dados e sistemas externos dependem do artefato modificado?** (Grafos de dependência, histórico de controle de versão e links de rastreabilidade bidirecional revelam o raio de impacto direto e indireto.)
2. **Quais casos e dados de teste existentes permanecem válidos, precisam de atualização ou devem ser desativados?**
3. **Quais novos testes precisam ser escritos para cobrir o comportamento modificado ou o script de migração?**
4. **Qual deve ser o tamanho da suíte de regressão executada para manter o risco residual aceitável?**

### Quando a análise de impacto fica difícil

Mesmo equipes experientes enfrentam atritos ao conduzir análise de impacto em sistemas antigos. A CTFL aponta vários obstáculos clássicos:

- **Especificações e documentação ausentes, desatualizadas ou imprecisas** (conhecimento informal perdido quando autores originais saíram).
- **Rastreabilidade fraca ou quebrada** entre requisitos, módulos de código, esquemas de banco e casos de teste.
- **Casos de teste sem manutenção ou mal documentados**, nos quais ninguém confia ou compreende.
- **Conhecimento limitado do domínio ou falta de suporte de ferramentas** (sem mapeamento de dependências, sem testes automatizados de contrato, forte acoplamento).
- **Pouca atenção à manutenibilidade no projeto original**, fazendo até edições minúsculas reverberarem de modo imprevisível em módulos não relacionados.

:::predict A MetroTransit vai desativar seu portal legado de relatórios de quiosques no próximo mês. Um gerente argumenta: "Não precisamos testar porque estamos excluindo software, não adicionando funcionalidades." Como você responderia usando os princípios de teste de manutenção da CTFL?
**A desativação é um gatilho explícito de teste de manutenção.** Mesmo ao desligar uma aplicação, a equipe precisa testar a exatidão do arquivamento/migração de dados, verificar se registros arquivados podem ser restaurados e lidos durante a janela de auditoria de sete anos e confirmar que rotinas dependentes ou integrações parceiras falham de forma segura ou migram corretamente para o serviço substituto.
:::

:::warning Hotfixes emergenciais ainda exigem análise de impacto
Quando ocorre uma indisponibilidade crítica, engenheiros sentem pressão para publicar uma correção de uma linha imediatamente. Mesmo uma **verificação de impacto de cinco minutos** (conferir chamadores diretos, migrações de banco e rodar testes críticos de fumaça + confirmação) reduz drasticamente a chance de transformar uma queda em uma falha em cascata ainda pior.
:::

## Checklist prático antes de qualquer mudança de manutenção

Antes que a MetroTransit execute uma janela de modificação, migração ou desativação, a equipe alinha um portão objetivo de prontidão:

- **Identifique o gatilho** (modificação, migração ou desativação) e sua urgência (planejada versus emergencial).
- **Execute a análise de impacto** usando diffs do controle de versão, links de rastreabilidade e mapas de dependência para delimitar áreas alteradas e alvos de regressão.
- **Atualize o testware** (renove massas de teste antigas, ajuste asserções afetadas, adicione testes para novas verificações de migração ou ensaios de restauração de arquivos).
- **Ensaie o rollback e verifique a observabilidade** via pipelines automatizados de implantação para que regressões inesperadas possam ser revertidas com limpeza.
- **Documente o risco residual** para as partes interessadas quando limites de tempo impuserem uma janela emergencial mais curta de regressão e agende verificações complementares logo após a estabilização.

Ao tratar modificações, migrações e desativações com a mesma disciplina estruturada dedicada a novas funcionalidades, apoiada em análise de impacto e rastreabilidade confiável, as equipes protegem a disponibilidade sem paralisar a operação.
