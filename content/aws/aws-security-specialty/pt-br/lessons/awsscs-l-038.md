---
id: awsscs-l-038
exam: aws-security-specialty
objective_ids:
- awsscs-governance-6.2
lang: pt-br
title: Aplicar regras de implantação antes que os recursos sejam alterados
summary: Combine a validação de modelos e os controles no momento da implantação para encontrar configurações inseguras cedo e bloqueá-las no
  ponto de aplicação.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/cloudformation-guard.html
  title: Validate templates with Guard
  checked: '2026-12-13'
  expect:
  - policy-as-code tool
  - policy-as-code tool
- url: https://docs.aws.amazon.com/cloudformation-cli/latest/hooks-userguide/creating-and-managing-hooks.html
  title: Creating and managing CloudFormation Hooks
  checked: '2026-12-13'
  expect:
  - evaluate your CloudFormation resources before allowing stack creation, modification, or deletion
  - Set the Hook mode to either warn users about non-compliance or prevent non-compliant operations
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain6.html
  title: SCS-C03 Domain 6
  checked: '2026-12-13'
  expect:
  - Implement a secure and consistent deployment strategy for cloud resources
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: SCS-C03, in use beginning 2025-12-02
---

:::brief Cenário
Uma equipe de serviços financeiros descobre que os modelos de infraestrutura têm configurações inconsistentes de criptografia e acesso público. O pipeline de compilação verifica a sintaxe, mas um desenvolvedor ainda pode enviar um modelo válido que cria um recurso de armazenamento exposto. O líder de segurança quer feedback rápido durante o desenvolvimento e um controle central que avalie operações de pilha mesmo quando uma equipe usa um pipeline diferente.
:::

## O que você precisa saber

### Separe feedback de aplicação

Uma implantação segura precisa de controles em mais de um ponto. Uma verificação local ou de CI detecta erros perto de quem os criou e pode fornecer uma explicação útil em uma solicitação de pull. Um controle no limite da operação do CloudFormation avalia o recurso quando uma pilha é criada, atualizada ou excluída. Essas camadas tratam de modos de falha diferentes: uma verificação antecipada agiliza a correção, enquanto um ponto de aplicação reduz a dependência de que todas as equipes adotem o mesmo fluxo de trabalho.

O AWS CloudFormation Guard é uma ferramenta de política como código. Uma regra do Guard descreve configurações obrigatórias ou proibidas e avalia dados JSON ou YAML. Ela pode validar modelos do CloudFormation, conjuntos de alterações e outros documentos de configuração compatíveis. Uma regra pode verificar se um recurso tem uma configuração de criptografia ou se uma regra de rede não expõe amplamente uma porta administrativa. O Guard avalia os dados que recebe; ele não faz uma chamada à API da AWS nem garante, por si só, que uma implantação não possa ignorar a verificação.

O Guard pode ser executado em um editor, como gancho de pré-commit ou em uma compilação automatizada. O trabalho de CI deve falhar diante de uma violação de política e tornar o resultado visível para os revisores. As regras precisam de testes e responsáveis. Se uma exceção for legítima, represente-a com uma condição restrita e revisada, além de uma data de expiração ou processo de acompanhamento. Uma exceção ampla que permita silenciosamente todos os recursos anula o propósito do controle.

### Guard e Hooks do CloudFormation

Os Hooks do CloudFormation fornecem avaliação antes que o CloudFormation permita a criação, modificação ou exclusão de pilhas. Um Guard Hook usa regras do Guard como lógica de avaliação. Outras opções de Hook incluem controles proativos do Catálogo de Controles do AWS Control Tower, controles de proteção de dados e continuidade dos negócios, Lambda Hooks e Hooks personalizados. Selecione o mecanismo com base na origem do controle e na responsabilidade operacional.

Os Hooks podem ser configurados para emitir um aviso ou impedir operações não conformes. O modo de aviso permite observar e ajustar antes da aplicação, mas não bloqueia uma alteração arriscada. Uma implantação deliberada pode começar com avisos, revisar descobertas e falsos positivos e, em seguida, passar tipos de recursos selecionados para o modo de bloqueio. O escopo da aplicação é importante: especifique quais tipos de recursos, pilhas e ações são avaliados e verifique se o Hook está ativo em todas as contas e Regiões em que a política deve ser aplicada.

Os Guard Hooks podem avaliar tipos de recursos, modelos de pilha inteiros, conjuntos de alterações ou recursos da API do Cloud Control, dependendo da configuração. Eles podem ser aplicados a ações de criação, atualização e exclusão. Isso os torna úteis para controles que precisam abranger mais de um pipeline de autoria. No entanto, um Hook não substitui a autorização do IAM, as políticas de controle de serviço nem o monitoramento em tempo de execução. Ele avalia a configuração dentro do escopo e da política definidos. Não responde a todas as perguntas sobre identidade, acesso a dados ou desvio de configuração posterior.

### Crie regras precisas e fáceis de manter

Uma regra deve expressar um controle em termos que a equipe possa verificar. “Todo bucket deve ser seguro” é vago demais. Uma regra útil identifica o tipo de recurso e a propriedade ou condição que expressa o controle pretendido. Use regras nomeadas para verificações reutilizáveis e mantenha-as simples o bastante para serem revisadas. A AWS observa que regras complexas podem ser difíceis de manter e testar.

Teste exemplos conformes e não conformes. Inclua casos limítrofes, como um recurso cuja criptografia usa uma chave gerenciada pelo cliente ou uma política de armazenamento que concede acesso a uma entidade principal de serviço específica. Não escreva uma regra que pressuponha que uma propriedade está sempre presente se os modelos puderem omiti-la validamente e depender de um padrão do serviço. Confirme a especificação de recursos da AWS e o comportamento do serviço antes de definir a semântica da política.

## Como funciona na prática

A equipe define uma política que exige a configuração de criptografia aprovada para os recursos de armazenamento selecionados. Os autores executam o Guard localmente, e o CI executa as mesmas regras versionadas nos modelos antes da mesclagem. O pipeline publica resultados legíveis por máquina e torna a falha da política uma verificação obrigatória. Os testes das regras incluem um exemplo conforme e casos de criptografia ausente, configuração mais fraca e exceção válida.

Separadamente, a equipe de segurança na nuvem configura um Guard Hook para os tipos de recursos relevantes nas contas de produção. Ele começa no modo de aviso enquanto a equipe mede as descobertas. A equipe examina cada aviso, corrige os modelos e restringe quaisquer exceções necessárias. Depois que os critérios de implantação são atendidos, o Hook muda para o modo de bloqueio. Uma operação de pilha que falha no Hook é investigada por meio do resultado do Hook e do evento de implantação; os operadores não contornam o controle implantando por um segundo caminho.

Uma regra representativa pode expressar a intenção da seguinte forma. A sintaxe exata do Guard depende das propriedades do recurso e da versão da regra, então valide a regra com a CLI do Guard instalada e teste os modelos antes de usá-la:

```guard
let storage = Resources.*[ Type == "AWS::S3::Bucket" ]

rule storage_requires_encryption when %storage !empty {
    %storage.Properties.BucketEncryption exists
}
```

Essa verificação simples apenas afirma que a propriedade de criptografia existe. A política de produção talvez precise inspecionar o algoritmo configurado, a referência à chave, as exceções e as interações com recursos existentes. Uma regra sintaticamente válida ainda pode ser semanticamente fraca. Mantenha os testes das regras junto delas e exija revisão quando qualquer um dos dois mudar.

| Controle | Quando avalia | Principal valor | Principal limitação |
|---|---|---|---|
| Guard no CI | Antes da mesclagem ou implantação | Feedback rápido e testes de política repetíveis | Abrange apenas fluxos de trabalho que o executam |
| Guard Hook | Em operações compatíveis do CloudFormation ou Cloud Control | Aviso centralizado ou prevenção no momento da operação | Aplica-se apenas ao escopo e às ações configurados |
| Políticas do IAM e da organização | Quando uma solicitação de API é autorizada | Limita quem pode executar classes de ações | Não valida todas as propriedades dos recursos |
| Avaliação do AWS Config | Na configuração registrada do recurso | Detecta e informa o estado de conformidade | Geralmente avalia depois que a configuração existe |

Um fluxo de trabalho maduro acompanha tanto o status da política quanto a cobertura da implantação. Um resultado verde no CI não prova que o Hook de produção está ativo. Um aviso do Hook não prova que todos os modelos são verificados no controle de origem. Registre a versão da regra, a configuração do Hook, as contas e Regiões de destino, o modo e o responsável pela exceção. Durante uma revisão de controle, compare esses registros com os caminhos reais de implantação e o inventário de contas.

:::predict Um modelo passa nas verificações locais de sintaxe do Guard, mas as equipes podem implantar por meio de pipelines diferentes. O que fornece uma decisão central no momento da operação?
Use um CloudFormation Hook configurado adequadamente para avaliar as operações de pilha e confirme o modo de aplicação e a cobertura das operações relevantes.
:::

:::warning Armadilhas comuns
- **Tratar a validação do Guard como prevenção de implantação.** Uma verificação da CLI só bloqueia uma operação se o pipeline respeitar seu resultado; use um Hook para avaliação no momento da operação.
- **Deixar um Hook no modo de aviso indefinidamente.** Avisos são evidências, não aplicação. Defina um critério de transição e um responsável.
- **Escrever regras vagas ou amplas demais.** Teste propriedades específicas dos recursos e exceções válidas para evitar falsos negativos e bloqueios desnecessários de alterações.
- **Pressupor que a cobertura do Hook é global.** Confirme os tipos de recursos, ações, contas, Regiões e filtros de pilha na configuração real.
- **Usar verificações de política no lugar de controles de acesso.** Guard e Hooks não substituem o IAM, as proteções da organização nem a detecção em tempo de execução.
- **Ignorar a manutenção das regras.** Versione as regras, teste as alterações e documente quem aprova exceções para manter o controle compreensível.
:::

:::exam-lens Foco no exame
- Diferencie a validação de modelos em um pipeline de desenvolvimento da avaliação durante operações de pilha.
- Escolha o Guard para verificações de política como código em configurações JSON ou YAML.
- Reconheça que os Hooks podem emitir avisos ou impedir operações não conformes.
- Avalie o escopo do controle, incluindo tipos de recursos, ações e locais de implantação.
- Combine a política de implantação com controles de identidade e monitoramento após a implantação.
:::

## Resumo

- O Guard verifica a configuração em relação a regras de política explícitas e pode ser executado antes de uma implantação.
- Os Hooks do CloudFormation avaliam operações configuradas e podem emitir avisos ou bloquear.
- A aplicação depende do modo e do escopo do Hook, que devem ser revisados em todas as contas e Regiões.
- As regras precisam de testes, responsáveis definidos e exceções restritas.
- As verificações de política complementam a autorização do IAM e o monitoramento de conformidade.
