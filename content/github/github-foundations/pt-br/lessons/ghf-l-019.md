---
id: ghf-l-019
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-4.3
lang: pt-br
title: Escolha os planos do Copilot de acordo com o limite de governança
summary: Alinhe os controles do plano do Copilot à necessidade de gerenciamento centralizado de políticas e licenças por parte de uma pessoa,
  organização ou empresa.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/get-started/plans
  title: Plans for GitHub Copilot (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Made for organizations and enterprises, this plan offers centralized management and Copilot policy control
  - This plan includes all the features of Copilot Business
- url: https://docs.github.com/en/copilot/how-tos/copilot-in-your-ide/set-up-copilot
  title: Set up Copilot (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - access to GitHub Copilot through a free or paid plan, or through an organization or enterprise
  - configure it for your environment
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
Uma empresa de software tem 38 desenvolvedores usando assinaturas pessoais do Copilot. A equipe de segurança não consegue controlar o acesso de forma centralizada nem aplicar políticas da organização, e o setor de compras quer que as licenças sejam atribuídas pela empresa. Antes de recomendar uma implementação, o administrador precisa distinguir um plano pessoal das opções para organizações e empresas.
:::

## O que você precisa saber

### Acesso individual e controle organizacional

A escolha do plano do Copilot começa por identificar quem é o titular da assinatura e quem precisa administrá-la. Os planos individuais são voltados ao acesso de uma pessoa. O Pro oferece a uma pessoa acesso mais amplo a modelos e uma cota mensal de créditos de IA. O Pro+ inclui os recursos do Pro e uma cota maior. Esses planos atendem a um desenvolvedor que faz uma escolha individual, sujeito às políticas da organização que possam se aplicar à sua conta.

O Copilot Business é a opção organizacional para gerenciamento centralizado. Os administradores podem atribuir licenças aos membros da organização e gerenciar políticas e controles de uso. Isso o torna relevante quando os setores de compras, segurança e engenharia precisam de um único limite de governança. A distinção principal é o controle administrativo, não a afirmação de que todos os recursos são diferentes. O Business oferece muitos dos mesmos tipos de assistência de programação encontrados nos planos individuais, acrescentando controle no nível da organização.

O Copilot Enterprise foi desenvolvido para empresas que usam o GitHub Enterprise Cloud. Ele inclui os recursos do Business e acrescenta recursos empresariais. Um proprietário da empresa toma a decisão sobre o plano para as organizações dentro da empresa. Portanto, um administrador de equipe não deve tratar uma implementação empresarial como uma compra isolada da equipe quando a empresa já governa o acesso ao Copilot.

### As políticas fazem parte da decisão

O gerenciamento centralizado não significa que todos os recursos ficam disponíveis automaticamente. A disponibilidade de recursos e modelos pode estar sujeita às políticas dos administradores e aos controles de gastos. Os administradores devem confirmar quais recursos estão habilitados, quais regras de uso se aplicam e quem pode conceder licenças. Usuários individuais podem ver um recurso que a política da organização limita ou podem não ter acesso a um recurso disponível em outro plano.

Uma comparação confiável separa o escopo do plano dos nomes dos recursos. Pergunte quem paga, quem atribui o acesso, quem define a política e se a organização pertence a uma empresa. Em seguida, compare a elegibilidade para recursos e modelos com a documentação atual. Evite usar os nomes dos planos como sinônimo de um modelo específico, pois a disponibilidade muda e as políticas podem impor restrições adicionais.

### Controles de uso e custo

Os planos para organizações e empresas têm cobrança por licença e condições para créditos de IA descritas na documentação atual dos planos. Esses valores podem mudar, então os administradores devem consultar a página de cobrança atualizada antes de fazer o orçamento. Na prática, defina regras para atribuição de licenças e monitore os controles de uso antes de uma implementação ampla. Um projeto-piloto pode revelar se o modelo de políticas se adequa à forma de trabalho das equipes sem conceder acesso a todos os funcionários de uma só vez.

O limite da licença também afeta o suporte. Quando um usuário sai de uma equipe, um administrador pode recuperar uma licença gerenciada pela organização de acordo com o processo da organização. Uma assinatura pessoal é gerenciada pelo próprio usuário. Definir claramente quem é responsável reduz dúvidas durante o desligamento e a revisão de auditoria.

## Como funciona na prática

Primeiro, a empresa confirma que seus repositórios e sua organização estão hospedados no GitHub Enterprise Cloud; em seguida, avalia o Business em relação aos requisitos do Enterprise. Um administrador revisa as configurações do Copilot da organização, escolhe os padrões de política desejados e concede licenças a um grupo-piloto. Os desenvolvedores recebem acesso pela organização, em vez de comprarem assinaturas individuais. Antes de aumentar o número de licenças atribuídas, a equipe verifica os modelos aprovados, os controles de uso e os procedimentos de suporte.

Uma comparação para o setor de compras deve registrar os critérios reais da decisão, em vez de usar um rótulo vago:

## Comparação

| Necessidade | Plano individual | Copilot Business | Copilot Enterprise |
| --- | --- | --- | --- |
| A pessoa escolhe a própria assinatura | Adequado ao modelo de titularidade pessoal | A organização atribui o acesso | A empresa governa a escolha do plano |
| Política central da organização | Não é o limite principal do plano | Gerenciamento centralizado e controles de política | Inclui os recursos do Business |
| Recursos específicos para empresas | Não é a base da escolha | Recursos para organizações | Recursos empresariais adicionais |
| Revisão antes da implementação | Verifique a elegibilidade pessoal e as políticas | Confirme as configurações e as licenças da organização | Confirme a titularidade e a elegibilidade da empresa |

Neste cenário, o administrador registra o Business como candidato inicial, pois a necessidade declarada é o controle de licenças e políticas em toda a organização. Ainda cabe ao proprietário da empresa verificar se os requisitos no nível empresarial ou um contrato existente tornam o Enterprise o escopo adequado. Ninguém deve deduzir a resposta apenas pelo número de funcionários.

### Transforme requisitos em uma revisão de plano

Uma revisão útil começa por registrar os controles necessários como verificações observáveis. Por exemplo, “a equipe de segurança precisa controlar o acesso” deve se transformar em perguntas sobre quem concede e revoga licenças, onde as políticas são definidas e se um administrador pode restringir recursos. A afirmação “relatórios empresariais” deve ser validada com a documentação empresarial atual, em vez de ser presumida com base no nome de um plano. Assim, a discussão permanece ligada às necessidades operacionais.

A página de comparação de planos é uma referência dinâmica. A matriz de recursos, a disponibilidade de modelos, as cotas e os termos comerciais podem mudar. O raciocínio que permanece válido é identificar primeiro o limite da conta e, em seguida, verificar o recurso relevante naquele momento. Se uma equipe precisar de um modelo específico, o administrador verifica tanto a elegibilidade do plano quanto as configurações de política. Se um fluxo de trabalho exigir a revisão de código do Copilot, verifica se a combinação de plano e editor é compatível.

Os administradores também devem distinguir a atribuição de uma licença do acesso a um repositório. Uma licença do Copilot não concede permissões aos repositórios do GitHub. O acesso aos repositórios continua seguindo as funções e políticas normais da organização ou da empresa. Da mesma forma, escolher um plano não elimina a responsabilidade da equipe de revisar as alterações geradas, proteger segredos ou seguir práticas de desenvolvimento seguro.

Para um projeto-piloto, registre o grupo de teste, a política pretendida, a pessoa responsável pela aprovação e a data da revisão. Peça aos participantes que confirmem se os recursos esperados aparecem no editor compatível que utilizam. Colete evidências das configurações e do uso real e, em seguida, ajuste as políticas antes de atribuir licenças a um grupo maior. Quando um usuário tiver acesso por várias vias, esclareça qual organização é titular da licença e quais políticas se aplicam. Isso evita atribuir o comportamento de uma conta ao plano errado.

Os detalhes de preços não são um atalho confiável para a escolha do plano. Eles podem variar conforme o tipo de cobrança e mudar com o tempo. O objetivo do exame é distinguir os escopos Individual, Business e Enterprise, além de compreender o papel das políticas. Para valores exatos e critérios de elegibilidade, o administrador responsável pela implementação deve consultar as páginas de compra atuais.

### Diagnóstico trabalhado: relacionar a necessidade de governança ao limite da conta

A empresa tem 38 desenvolvedores e quer que o setor de compras atribua e revogue o acesso de forma centralizada. O tamanho da equipe, por si só, não diferencia Business de Enterprise. Primeiro confirme se a organização já é governada pelo GitHub Enterprise Cloud e se há necessidade de recursos de nível empresarial ou um contrato existente. Se a necessidade concreta for gerenciar assentos e controles de políticas no nível da organização, Business é uma opção inicial relevante. Enterprise entra na comparação quando o responsável corporativo precisa governar organizações ou a equipe precisa de um recurso empresarial documentado.

Antes do piloto, registre verificações observáveis: quem atribui e revoga assentos, onde a política de recursos é definida, quais recursos os participantes do piloto podem usar e como os controles de uso são monitorados. Confirme a combinação de plano e política na documentação atual antes de prometer acesso a modelos ou definir o orçamento. As permissões do repositório continuam sendo um controle separado; uma licença do Copilot não concede acesso aos repositórios.

:::predict Evidência: o setor de compras quer assentos atribuídos pela organização e políticas de recursos gerenciadas centralmente para 38 desenvolvedores. A empresa já usa GitHub Enterprise Cloud, mas a equipe ainda não identificou necessidade de recursos empresariais adicionais. O tamanho da equipe exige automaticamente o Enterprise?
Não. O tamanho da equipe não determina o limite do plano. Compare o Business para os controles de assentos e políticas no nível da organização descritos e peça ao responsável corporativo que confirme se requisitos específicos ou um contrato existente tornam Enterprise o escopo correto. Confirme a elegibilidade atual dos recursos e as configurações de política antes da implantação.
:::

:::warning Erros comuns
- Tratar o Pro como uma licença organizacional porque muitos funcionários o usam. Diferencie a titularidade individual das licenças atribuídas centralmente.
- Presumir que Business e Enterprise são intercambiáveis. O Enterprise destina-se a clientes do GitHub Enterprise Cloud e inclui recursos empresariais adicionais.
- Presumir que todos os modelos ou recursos estão habilitados por padrão. Revise as políticas dos administradores e os controles de gastos.
- Fazer o orçamento com base em capturas de tela antigas ou preços lembrados. Consulte a documentação atual de planos e cobrança.
- Conceder acesso a todos os membros antes da revisão das políticas. Faça um projeto-piloto com um grupo definido e verifique a experiência real.
:::

:::exam-lens Foco do exame
- Identifique se a necessidade é de acesso pessoal, controle organizacional ou recursos empresariais.
- Reconheça o gerenciamento centralizado e o controle de políticas como objetivos do plano Business.
- Reconheça que o Enterprise inclui os recursos do Business e acrescenta recursos empresariais.
- Considere as políticas dos administradores e os controles de gastos ao avaliar a disponibilidade de recursos.
:::

## Resumo

- Os planos individuais são, em geral, escolhidos e têm como titular uma pessoa.
- O Business oferece licenças gerenciadas pela organização e controles de políticas e uso.
- O Enterprise acrescenta recursos empresariais para clientes elegíveis do GitHub Enterprise Cloud.
- Os proprietários da empresa tomam decisões sobre os planos para as organizações dentro da empresa.
- Antes da implementação, verifique os critérios atuais de elegibilidade, as políticas e os detalhes de cobrança.
