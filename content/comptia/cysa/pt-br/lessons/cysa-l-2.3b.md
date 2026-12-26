---
id: cysa-l-2.3b
exam: cysa
exam_version: V4 (CS0-004), launched 2026-06-23
objective_ids:
- cysa-2.3
lang: pt-br
title: 'Mitigação e correção: aplicação de patches, controles compensatórios, exceções e validação'
summary: Como corrigir ou reduzir uma vulnerabilidade quando aplicar patch é fácil, difícil ou impossível, e como comprovar que a correção funcionou.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/40/r4/final
  title: SP 800-40 Rev. 4, Enterprise Patch Management Planning (NIST)
  checked: 2026-11-23
  expect:
  - patch management
- url: https://csrc.nist.gov/glossary/term/compensating_controls
  title: Compensating controls (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - compensating
- url: https://www.cisa.gov/known-exploited-vulnerabilities-catalog
  title: Known Exploited Vulnerabilities Catalog (CISA)
  checked: 2026-11-23
  expect:
  - known exploited vulnerabilities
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
A lista de prioridades está pronta e três chamados encontram obstáculos. O sistema financeiro usa uma versão do sistema operacional suportada pelo fabricante, que se recusa a aplicar um patch antes do próximo trimestre. Um servidor de banco de dados de produção não pode ser reiniciado fora da janela trimestral. Uma estação de diagnóstico por imagem usa uma versão do Windows sem suporte porque o software do scanner não funciona em versões mais recentes. Correção é o ponto em que segurança encontra operações, e a resposta raramente é apenas “aplique o patch”.
:::

## O que você precisa saber

### Opções de correção

Para cada vulnerabilidade, escolha uma ou mais destas ações:

| Opção | Efeito | Quando usar |
| --- | --- | --- |
| Aplicar patch ou atualizar | Remove a falha | Padrão para software com suporte |
| Alterar configuração | Desabilita o recurso ou serviço vulnerável | Quando uma configuração evita a falha, como desativar SMBv1 ou remover um módulo |
| Controle compensatório | Reduz o risco enquanto a falha permanece | Quando não é possível aplicar patch agora ou nunca |
| Patch virtual | Uma regra de WAF, IPS ou EDR bloqueia o padrão de exploit | Enquanto aguarda correção do fabricante |
| Isolar ou segmentar | Remove caminhos de rede até o ativo | Sistemas legados e sem suporte |
| Desativar o ativo | Remove o ativo de uso | Sistemas desnecessários ou no fim de vida |
| Aceitar o risco | A gerência mantém o risco de forma consciente | Risco baixo ou custo muito maior que o benefício |

O glossário do NIST descreve controles compensatórios como salvaguardas usadas no lugar dos controles recomendados, que oferecem proteção equivalente ou comparável. Eles precisam ser efetivos, testados, documentados e ter prazo de validade.

### Gerenciamento de patches como processo

O NIST SP 800-40 Rev. 4 trata patches como manutenção rotineira com processo definido, não como uma sequência de emergências. Elementos:

- **Inventário e responsáveis.** Quais sistemas, quem responde por eles e qual janela de manutenção.
- **Categorias de manutenção.** Atualizações mensais de rotina e atualizações emergenciais para falhas exploradas.
- **Testes.** Um grupo piloto ou ambiente de staging antes da implantação ampla.
- **Implantação com reversão.** Backup ou snapshot, plano para reverter e critérios claros de sucesso.
- **Verificação.** Confirmar que o patch foi aplicado, que o serviço funciona e que o scanner confirma.
- **Métricas.** Tempo para aplicar patches por prioridade, cobertura de patches e idade do backlog.

### Obstáculos e como tratá-los

Motivos comuns para um sistema vulnerável continuar sem correção:

- **Interrupção de processos de negócio.** O serviço não pode parar. Planeje redundância, aplicando o patch em um nó de cada vez, ou marque uma janela acordada.
- **Software legado ou no fim de vida.** Não há correções. Isole, restrinja acesso, monitore com atenção e planeje a substituição.
- **Dependência do fabricante e contratos.** Contratos de suporte podem exigir aprovação do fabricante para mudanças. Levante o problema cedo e acompanhe os compromissos.
- **Risco de compatibilidade.** Um patch pode quebrar a aplicação. Teste e mantenha uma reversão pronta.
- **Impedimentos como certificação.** Dispositivos regulados podem exigir nova validação após qualquer mudança.

Quando não for possível corrigir no prazo, documente a exceção: o que ficará vulnerável, por quê, controles compensatórios, responsável pela aprovação, data de validade e revisão. A aceitação de risco assinada pelo responsável pelo sistema ou por alguém com autoridade faz parte do programa, não é uma brecha.

### Correção segura de código

Para falhas em aplicações, corrija o código. Use consultas parametrizadas contra injeção, codifique a saída contra cross-site scripting, aplique autorização em cada solicitação para falhas de controle de acesso, atualize bibliotecas vulneráveis e troque segredos vazados. Acrescente um teste de regressão para cada correção.

### Validação

A correção só termina após a verificação:

1. **Faça nova varredura** do ativo usando o mesmo método que encontrou a falha.
2. **Teste a função** para confirmar que o serviço ainda funciona.
3. **Verifique logs e monitoramento** em busca de efeitos colaterais.
4. **Encerre o chamado** com evidências, como ID da varredura e números das versões.
5. **Observe reincidências.** Se a falha voltar, procure o template, a imagem ou o script que a reintroduziu.

## Como funciona na prática

Analise os três chamados bloqueados.

**Sistema financeiro, o fabricante não fornecerá patch neste trimestre.** A falha permite execução remota de código em um serviço da porta 8443. Aplique controles provisórios e documente-os:

```text
Exceção EX-2026-114
Ativo: fin-app-01     CVE: CVE-2024-XXXX (execução remota de código, KEV: não, EPSS 0.34)
Motivo: patch do fornecedor agendado para 2027-02-15
Controles compensatórios:
  1. Firewall: tcp/8443 permitido somente de 10.20.9.0/28 (servidores do aplicativo financeiro)
  2. Assinatura IPS ativada em modo de bloqueio (verificada com tráfego de teste em 2026-11-23)
  3. Alerta de EDR para processos filhos do executável do serviço
Responsável: diretor de TI Financeira      Aprovado: CISO 2026-11-23     Expira: 2027-03-01
```

**Banco de dados de produção, janela trimestral.** Verifique se a falha pode ser alcançada. Se for possível desativar o componente vulnerável pela configuração, teste em staging e aplique a mudança reiniciando somente o componente. Caso contrário, agende o patch para a próxima janela e restrinja a rede agora.

```text
-- verify the vulnerable feature is unused before disabling
SELECT feature_name, usage_count FROM audit_feature_usage WHERE feature_name='legacy_xml_import';
-- result: usage_count 0 over 12 months -> safe to disable
```

**Estação de diagnóstico por imagem com sistema sem suporte.** Coloque-a em uma VLAN própria com firewall de negação padrão que permita somente o servidor PACS e o servidor de atualizações do fabricante. Desabilite armazenamento USB, habilite lista de permissão de aplicações e monitore o host com um sensor de rede. Registre um plano de substituição com uma data.

**Feche o ciclo.** Após a janela de patches, execute outra varredura.

```text
Scanner rescan summary (generic export)
Host db-02: plugin 192345 (not found in latest scan)    -> verified fixed
Host fin-app-01: plugin 188233 present, mitigated by EX-2026-114 -> status: mitigated, not fixed
```

Observe a diferença no campo de status. “Mitigada” mantém o item no painel com data de validade. “Corrigida” o remove.

### Mudanças emergenciais

Quando uma falha listada no KEV afeta um sistema exposto à internet, use um processo de mudança emergencial: aprovação mais rápida, ação imediata e documentação completa em seguida. Combine os responsáveis pela aprovação com antecedência para que o processo funcione às 02:00.

### Exemplo resolvido: diferenciar mitigação de correção

Há uma atualização crítica disponível para um servidor de aplicação com suporte, mas o responsável pelo serviço informa que a integração do fornecedor ainda não concluiu os testes de compatibilidade. O servidor processa registros internos de casos e pode ser acessado por um conjunto limitado de hosts de aplicação. A equipe de segurança não deve dispensar a atualização apenas pela preocupação do responsável, nem exigir uma alteração não testada em produção sem um plano de reversão.

O responsável pelo serviço informa a dependência do fornecedor, o cronograma de testes e a data da próxima versão. O gerente de vulnerabilidades consulta o inventário e os registros de rede para confirmar quais hosts de aplicação alcançam o servidor. A equipe de operações verifica se é possível restringir o acesso sem interromper o fluxo de casos. A alteração é documentada, revisada e testada para o intervalo de origens previsto. Um responsável de operações recebe a tarefa de monitorar e há um caminho de alerta definido para conexões inesperadas. Essas medidas reduzem a exposição enquanto prossegue o trabalho de compatibilidade.

O registro da exceção identifica os ativos afetados, a vulnerabilidade, o serviço de negócio, o responsável pelo risco, a justificativa, as evidências de controle, o risco residual, a data de expiração e a próxima revisão exigida. Ele se vincula a um chamado de correção com uma etapa de teste e uma janela planejada de implantação. A data de revisão deve anteceder a expiração da exceção para que o responsável tenha tempo de agir se os testes falharem. Se a exposição do sistema aumentar ou o monitoramento parar, a equipe reavalia imediatamente em vez de aguardar o lembrete do calendário.

Após uma implantação bem-sucedida, a equipe verifica a versão instalada e executa uma varredura de validação apropriada. O resultado deve mostrar que o componente afetado não está mais presente ou vulnerável. Se o scanner informar a mesma constatação, investigue se a correção falhou, se a varredura alcançou outra instância ou se a detecção está desatualizada. Mantenha a exceção aberta até que as evidências resolvam a divergência. Depois atualize o registro para corrigido e mantenha as evidências da alteração. Essa distinção reconhece a redução do risco pelos responsáveis do serviço e mantém visível o trabalho restante.

:::predict Um servidor legado não pode ser corrigido esta semana, e seu responsável solicita uma exceção de seis meses. O que o gerente de vulnerabilidades deve exigir antes de decidir?
Exija um responsável nominal pelo risco, o motivo de negócio, evidências da exposição atual, um controle compensatório com prazo e uma data de revisão mais próxima vinculada ao plano de correção. Confirme se o controle está funcionando e defina como a equipe detectará mudanças no risco. Uma exceção registra a aceitação do risco residual; não marca a falha como corrigida. Valide novamente após a alteração aprovada e encerre somente quando as evidências mostrarem que a condição vulnerável foi eliminada.
:::

:::warning Erros comuns
- **Marcar um controle compensatório como correção.** Mantenha o item aberto com status “mitigado” até aplicar a correção real.
- **Criar exceções sem data de validade.** Exceções permanentes viram exposição permanente.
- **Aplicar patches sem plano de reversão.** Se o patch quebrar a aplicação, é preciso voltar.
- **Não testar o controle compensatório.** Uma regra de firewall que nunca foi exercitada pode não funcionar. Teste com tráfego real.
- **Corrigir a instância, não a origem.** Atualize a imagem-base ou o template para não reintroduzir a falha na próxima implantação.
- **Pular a aprovação do responsável.** Aceitar risco é uma decisão de negócio. Segurança aconselha; os responsáveis decidem.
:::

:::exam-lens Foco do exame
- Escolha entre aplicação de patch, alteração de configuração, controle compensatório, isolamento, aceitação e remoção.
- Identifique impedimentos comuns à correção e como contorná-los.
- Escreva ou avalie um registro de exceção: escopo, controle, responsável e validade.
- Descreva etapas de validação e evidências da correção.
- Explique como tratar mudanças emergenciais para falhas exploradas ativamente.
:::

## Resumo

- Há várias opções válidas de correção. A escolha depende do risco, custo e restrições.
- Controles compensatórios e patches virtuais reduzem o risco temporariamente e precisam ser testados e limitados no tempo.
- Gerenciamento de patches é um processo com testes, reversão, verificação e métricas.
- Exceções precisam de responsáveis, aprovações e validade.
- Nova varredura e teste funcional fecham o ciclo de correção.
