---
id: dbde-l-033
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-gov-4
lang: pt-br
title: Aplicar políticas de tags governadas com ABAC
summary: Revise os controles de segurança do Unity Catalog para o objetivo de governança selecionado.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/data-governance/unity-catalog/abac/core-concepts
  title: Core concepts for attribute-based access control (ABAC)
  checked: '2026-12-13'
  expect:
  - these attributes are represented through governed tags
- url: https://docs.databricks.com/aws/en/data-governance/unity-catalog/abac/requirements
  title: Requirements, quotas, and limitations for row filter and column mask policies
  checked: '2026-12-13'
  expect:
  - To use ABAC policies, you must use one of the following compute configurations
  - ABAC policies use governed tags, not ungoverned tags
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
Uma empresa de serviços financeiros marcou colunas confidenciais em um catálogo e quer que uma única regra de mascaramento cubra as tabelas atuais e futuras. Os responsáveis pelos dados cuidam da classificação, enquanto uma equipe central de governança cuida da lógica das políticas. Uma auditoria pergunta como a equipe pode aplicar uma regra consistente sem dar a todos os responsáveis por tabelas a capacidade de removê-la.
:::

## O que você precisa saber

### Componentes básicos do ABAC

O controle de acesso baseado em atributos (ABAC) do Unity Catalog avalia políticas com base nos atributos associados aos objetos protegíveis. Tags governadas são atributos de chave e valor definidos no nível da conta e aplicados a catálogos, esquemas, tabelas, colunas e outros objetos protegíveis compatíveis. Uma política tem um escopo, condições, principais e uma ação. As políticas de filtro de linhas e máscara de colunas usam a lógica de UDFs SQL; as condições de tags determinam quais tabelas ou colunas a política tem como alvo.

O escopo determina onde a política é avaliada. As políticas de filtro de linhas e máscara de colunas podem ser associadas a um catálogo, esquema ou tabela. Uma política de catálogo pode cobrir tabelas descendentes que atendam aos critérios; uma política de esquema cobre as tabelas desse esquema; uma política de tabela tem como alvo uma única tabela. Tags e condições determinam quais objetos descendentes correspondem de fato. Isso significa que uma política pode cobrir objetos futuros depois que eles receberem tags governadas correspondentes, mas não classifica automaticamente todos os novos objetos.

Tags governadas são um controle de segurança porque a atribuição de tags pode alterar qual política se aplica. Uma taxonomia de tags deve ter valores definidos e permissões limitadas para atribuição. Tags não governadas não substituem tags governadas nas condições ABAC. A equipe deve separar o direito de criar uma política do direito de classificar uma coluna e monitorar ambas as ações.

### Comportamento das políticas de linhas e colunas

Uma política de filtro de linhas identifica uma função que avalia os dados das linhas. Uma política de máscara de colunas identifica colunas usando condições de tags e, em seguida, aplica uma função compatível a esses valores. `TO` especifica os usuários, grupos ou principais de serviço sujeitos à política; `EXCEPT` pode isentar principais identificados pelo nome. Evite isenções abrangentes. Um proprietário de função ou uma identidade de pipeline que processe dados protegidos pode precisar de uma exceção analisada cuidadosamente, mas essa exceção deve ser restrita e documentada.

O ABAC não substitui as concessões comuns de acesso a objetos. Um usuário ainda precisa do acesso apropriado à tabela, como `SELECT`, e dos privilégios necessários de uso do contêiner. Quando as condições da política correspondem, o ABAC limita as linhas ou mascara os valores durante a execução da consulta. Portanto, uma concessão bem-sucedida responde “este principal pode acessar o objeto?”, enquanto a regra ABAC responde “quais dados ou valores correspondentes este principal pode ver?”

Use ABAC quando a mesma regra deve acompanhar tags governadas em um ambiente amplo ou sujeito a mudanças, especialmente quando as responsabilidades dos responsáveis pelos dados e dos autores de políticas são distintas. Use um filtro ou máscara no nível da tabela quando a regra for exclusiva de uma tabela estável. As visualizações dinâmicas são úteis quando a equipe precisa de um formato selecionado, dados combinados ou uma interface de compartilhamento distinta. Evite duplicar três mecanismos sem um projeto claro, pois filtros ou máscaras sobrepostos podem gerar conflitos.

### Requisitos e operações

A documentação atual lista computação serverless ou computação standard no Databricks Runtime 16.4 ou posterior para filtros de linhas e máscaras de colunas ABAC. A computação dedicada tem requisitos adicionais, incluindo filtragem de controle de acesso granular para o caminho de runtime documentado. Antes da implantação, consulte a página de requisitos atual para verificar a configuração exata de computação. Uma carga de trabalho em um runtime mais antigo talvez não consiga acessar tabelas protegidas por ABAC, então um escopo amplo de política pode causar um incidente de disponibilidade.

Criar, editar ou excluir uma política requer `MANAGE` no objeto protegível ou sua propriedade. A visualização das definições de política requer acesso adequado a metadados, `MANAGE` ou propriedade. A UDF da política deve estar disponível e poder ser executada pela política. Durante a solução de problemas, inspecione as políticas efetivas para uma tabela e um usuário de destino. Se dois filtros ou máscaras distintos se aplicarem ao mesmo usuário e objeto, o Databricks poderá bloquear a consulta com um erro de conflito. Ajuste o escopo, as condições, os principais ou as atribuições de tags em vez de remover toda a proteção.

As alterações em políticas e tags podem levar algum tempo para se propagar. Estabeleça uma janela controlada de verificação após as alterações de classificação. Monitore falhas de consulta e confirme os resultados com identidades de teste autorizadas e restritas. Considere as tabelas novas desprotegidas até verificar se as tags governadas e a política correspondem. Isso evita a suposição equivocada de que associar uma política a um catálogo aplica automaticamente tags a todos os objetos descendentes.

### Tabela comparativa

| Necessidade | Abordagem ABAC | Por que se encaixa |
|---|---|---|
| Reutilizar uma máscara em muitas colunas confidenciais | Política de catálogo ou esquema que corresponda a uma tag governada de coluna | A classificação orienta a aplicação consistente |
| Aplicar um comportamento exclusivo a uma tabela | Filtro ou máscara no nível da tabela | O escopo permanece restrito ao objeto |
| Apresentar uma combinação transformada a um consumidor | Visualização dinâmica | A visualização define a interface selecionada |
| Dar a um usuário acesso de leitura | Privilégios de objeto, como `SELECT`, mais uso do contêiner | As restrições ABAC não concedem acesso básico |
| Diagnosticar um conflito de políticas | Inspecionar políticas efetivas, tags e principais correspondentes | Várias regras distintas podem bloquear o acesso |

## Como funciona na prática

Uma equipe de governança define uma tag governada, como `classification=email`, e concede direitos de atribuição somente ao grupo de administração de dados. Os responsáveis pelas tabelas aplicam a tag governada às colunas de email no catálogo relevante. O autor da política cria uma UDF com um tipo de retorno compatível com a coluna marcada, testa-a no ambiente de desenvolvimento e associa uma política de máscara de colunas ao catálogo ou esquema.

Um formato ilustrativo de política é:

```sql
CREATE FUNCTION governance.mask_email(value STRING)
RETURNS STRING
RETURN 'REDACTED';

CREATE POLICY protect_email
ON SCHEMA finance.customer_data
COLUMN MASK governance.mask_email
TO `account users`
FOR TABLES
WHEN has_tag('classification', 'restricted')
MATCH COLUMNS has_tag_value('classification', 'email') AS email_column
ON COLUMN email_column;
```

A gramática SQL exata e as cláusulas compatíveis devem ser verificadas na referência atual de `CREATE POLICY` e na disponibilidade do recurso na conta antes da execução. O exemplo comunica o projeto: definir o escopo da política, corresponder às tabelas marcadas, identificar colunas com tags governadas e aplicar uma função a essas colunas. Ele não concede `SELECT` à lista de principais.

A equipe de implantação verifica cada pré-requisito. Confirme que a tag existe como tag governada e que o valor permitido está escrito de forma consistente. Confirme que o responsável pelos dados pode atribuí-la e que o autor da política pode gerenciá-la. Confirme que a computação de destino atende ao requisito. Confirme que a UDF existe no Unity Catalog, que a identidade da política pode executá-la e que seu tipo de retorno é compatível com a coluna marcada. Em seguida, inspecione a visibilidade da política e os resultados efetivos usando um analista não isento e um grupo de exceção aprovado.

No primeiro teste, crie uma tabela descartável com um valor de email claramente sintético. Conceda ao analista acesso normal à tabela. Consulte como analista e verifique se a máscara aparece; consulte como integrante do grupo de privacidade autorizado e verifique se o valor original pretendido está disponível somente de acordo com a regra de exceção aprovada. Adicione uma segunda tabela sintética e aplique a tag governada para testar a correspondência automática. Por fim, teste uma tabela sem tags para confirmar que ela fica fora da correspondência pretendida pela política e, então, avalie se essa exclusão é aceitável ou revela uma lacuna de classificação.

Ao integrar tabelas de produção, acompanhe a cobertura de tags como um controle separado da implantação da política. Uma política pode ser sintaticamente válida e ainda assim não proteger nenhuma coluna se as tags estiverem ausentes. Por outro lado, uma condição ampla demais pode se aplicar às colunas erradas. Registre o nome e o escopo da política, as chaves e os valores das tags, os responsáveis, as exceções, os requisitos de computação, as identidades de teste e as etapas de reversão no registro da alteração. Use `SHOW EFFECTIVE POLICIES` quando um usuário relatar mascaramento inesperado ou acesso bloqueado e compare o resultado com as atribuições de tags governadas.

:::predict Uma política ABAC de catálogo mascara colunas marcadas com `classification=email`. A política está visível e sua UDF é válida, mas uma tabela recém-integrada retorna e-mails sem máscara; a coluna tem apenas uma tag não governada com a mesma chave e valor. O que a equipe de governança deve inspecionar?
Verifique a definição da tag governada e as permissões de atribuição, depois aplique a tag pelo processo aprovado de gestão de dados e confira a correspondência efetiva da política na tabela. Tags não governadas não atendem às condições ABAC. Confirme também a computação compatível e teste com identidades restritas e de exceção aprovadas antes de declarar cobertura. O escopo da política, por si só, não classifica a nova coluna.
:::

```oca-lab
{
  "id": "dbde-033-abac-coverage-branch",
  "type": "branch",
  "title": "Verifique a cobertura de políticas por tags governadas",
  "start": "tag",
  "nodes": {
    "tag": {
      "prompt": "Uma nova tabela retorna e-mails sem máscara sob uma política ABAC de catálogo. A coluna tem a tag não governada `classification=email`, enquanto a política corresponde a tags governadas. Qual é a próxima ação mais segura?",
      "choices": [
        {
          "label": "Amplie a condição da política para corresponder a qualquer tag com o mesmo texto visível.",
          "verdict": "avoid",
          "outcome": "A cobertura da política se torna ambígua e descontrolada",
          "explain": "A equipe deve usar tags governadas e permissões de atribuição aprovadas, não enfraquecer a condição da política para compensar uma classificação incorreta."
        },
        {
          "label": "Aplique a tag governada pelo processo aprovado de gestão de dados e inspecione a correspondência efetiva da política na tabela.",
          "verdict": "best",
          "outcome": "A classificação e a correspondência da política são verificadas em conjunto",
          "explain": "Uma tag não governada não atende à condição ABAC documentada. A atribuição de tags é uma responsabilidade de segurança separada do escopo da política.",
          "next": "test"
        }
      ]
    },
    "test": {
      "prompt": "A tag governada agora corresponde, e a UDF de mascaramento está disponível. Que evidências devem concluir a verificação de cobertura?",
      "choices": [
        {
          "label": "Trate a declaração da política de catálogo como prova de que todas as tabelas novas estão protegidas.",
          "verdict": "avoid",
          "outcome": "Tags ausentes ou computação incompatível podem passar despercebidas",
          "explain": "O escopo da política não classifica todos os objetos descendentes. Verifique as correspondências efetivas e os resultados das consultas no novo objeto."
        },
        {
          "label": "Verifique a computação compatível e teste o resultado mascarado com uma identidade de analista restrita e uma identidade de exceção aprovada.",
          "verdict": "best",
          "outcome": "A computação e os resultados específicos de cada identidade foram verificados",
          "explain": "Uma política visível não basta. A computação compatível e identidades representativas confirmam que a política correspondente é avaliada como esperado."
        }
      ]
    }
  }
}
```

:::warning Erros comuns
- **Usar tags não governadas.** As condições ABAC exigem tags governadas no fluxo de trabalho documentado de classificação de dados.
- **Presumir que o escopo da política classifica os dados.** O escopo determina onde ocorre a avaliação; as condições e tags determinam as correspondências.
- **Tratar `TO` como uma concessão de acesso a dados.** Ele seleciona quem está sujeito à restrição. As concessões de acesso à tabela continuam separadas.
- **Esquecer os requisitos de runtime.** Verifique o serverless ou o runtime e o modo de acesso compatíveis antes de associar políticas abrangentes.
- **Permitir atribuição de tags sem controle.** Um principal capaz de alterar tags de segurança pode modificar a cobertura da política.
- **Sobrepor filtros ou máscaras distintos.** Inspecione as políticas efetivas e consolide ou refine as condições correspondentes.
:::

:::exam-lens Foco do exame
- Descreva escopo, tags governadas, condições, principais, ações e UDFs em uma política ABAC.
- Diferencie ABAC de filtros e máscaras diretos de tabelas pelo dimensionamento e pelo modelo de governança.
- Explique que as políticas restringem a visibilidade, enquanto os privilégios de objeto continuam fornecendo o acesso básico.
- Identifique as permissões e a computação compatível necessárias para administrar e avaliar políticas.
- Diagnostique sistematicamente tags sem correspondência, runtimes desatualizados e políticas conflitantes.
:::

## Resumo

- O ABAC usa tags governadas e condições de política para aplicar controles dinamicamente em objetos protegíveis correspondentes.
- O escopo de catálogo, esquema e tabela determina o universo em que as condições da política são avaliadas.
- Filtros de linhas e máscaras de colunas usam UDFs; a atribuição de tags é uma responsabilidade de segurança separada.
- O ABAC acrescenta restrições e não substitui as concessões de acesso à tabela nem os privilégios de uso do contêiner.
- Verifique o runtime, os direitos sobre a política, a cobertura de tags, os resultados efetivos da política e as condições de conflito.
