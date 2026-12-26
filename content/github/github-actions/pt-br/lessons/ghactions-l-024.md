---
id: ghactions-l-024
exam: github-actions
objective_ids:
- gha-actions-5
lang: pt-br
title: Escolha um modelo de distribuição de ações
summary: Associe a distribuição pública, privada ou pelo Marketplace ao público, ao modelo de acesso e ao processo de lançamento.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/creating-actions/about-custom-actions
  title: About custom actions
  checked: '2026-12-13'
  expect:
  - your repository must be public
  - Actions can run directly on a machine or in a Docker container
- url: https://docs.github.com/en/actions/creating-actions/publishing-actions-in-github-marketplace
  title: Publishing actions in GitHub Marketplace
  checked: '2026-12-13'
  expect:
  - action.yml
  - GitHub Marketplace
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
---

:::brief Cenário
Uma empresa de software criou uma ação que aplica rótulos padrão e valida metadados de lançamento. Três grupos querem usá-la: equipes da mesma organização, repositórios de parceiros selecionados e clientes sem vínculo entre si. A liderança da plataforma precisa escolher como distribuir a ação para cada uso, sem presumir que uma listagem no Marketplace torne público o código privado nem que um repositório público conceda acesso a dependências exclusivas da empresa.
:::

## O que você precisa saber

### A distribuição começa pelo público

Uma ação é uma automação reutilizável descrita por metadados e implementada em JavaScript, Docker ou etapas compostas. Seu modelo de distribuição determina quem pode encontrá-la e acessar seu código-fonte. Um repositório público é uma opção simples quando se pretende permitir uma ampla reutilização e análise transparente. Os consumidores podem referenciar o repositório e um lançamento ou commit. A disponibilidade pública também significa que qualquer pessoa pode inspecionar o código-fonte da ação e a documentação associada. Portanto, credenciais, endpoints internos e detalhes proprietários de implementação não devem ser incluídos.

Um repositório privado mantém o acesso ao código-fonte restrito, mas o comportamento de acesso depende de onde a ação é usada. Em uma mesma organização, ações de repositórios privados podem permitir a reutilização interna quando as configurações de acesso da organização e do repositório autorizam isso. Uma ação privada não fica automaticamente disponível para todos os repositórios só por existir. Confirme a política da organização, a visibilidade do repositório e as permissões do fluxo de trabalho que consome a ação. Para compartilhar uma ação fora da organização proprietária, é necessário configurar deliberadamente uma forma de acesso compatível. Ela não deve ser tratada como um canal geral de distribuição pública.

O GitHub Marketplace é um canal de descoberta e listagem de ações públicas elegíveis. Uma listagem no Marketplace não transforma o repositório subjacente em conteúdo privado, e a publicação exige um repositório que atenda aos requisitos do Marketplace. Para que a listagem seja automática, o arquivo de metadados da ação precisa estar na raiz do repositório. Mantenha a listagem, o repositório do código-fonte, as tags de lançamento e as informações de suporte alinhados. Uma listagem é útil quando usuários externos precisam encontrar e avaliar uma ação reutilizável. Ela não é necessária para toda ação pública.

### Localização do repositório e referências

Os consumidores invocam uma ação especificando uma referência de repositório e, às vezes, um caminho dentro dele. A referência escolhida deve permitir um gerenciamento deliberado das mudanças. Uma referência a uma ramificação mutável pode apontar para outro código conforme os mantenedores fazem alterações. Uma tag de lançamento indica um limite de versão, enquanto um SHA completo de commit identifica uma revisão imutável do conteúdo do repositório. As orientações de segurança para quem chama a ação podem exigir que ações de terceiros sejam fixadas em SHAs completos de commit. O fabricante deve documentar as versões compatíveis e publicar alterações de modo que os usuários possam analisá-las.

Um repositório de ação pode conter documentação, testes e notas de lançamento junto com os metadados e a implementação. Se um repositório contiver várias ações em subdiretórios, cada ação terá sua própria localização de metadados, e os chamadores usarão uma referência com caminho. As expectativas para a listagem automática no Marketplace são diferentes: a ação destinada à listagem precisa ter seus metadados na raiz do repositório. Organize os repositórios de acordo com o público e o modelo de manutenção. Não espalhe cópias quase idênticas por vários repositórios, a menos que haja um motivo claro de propriedade ou compatibilidade.

### Elegibilidade e manutenção no Marketplace

Antes de publicar, consulte as instruções atuais do Marketplace para verificar os pré-requisitos e os metadados obrigatórios. No processo de publicação, o proprietário seleciona um repositório e informa os detalhes da listagem. Use um nome e uma descrição que expliquem a tarefa e classifique a ação em categorias adequadas. A aceitação dos termos faz parte da publicação. O repositório precisa expor os metadados da ação no local esperado pelo Marketplace. Essas verificações tornam a listagem compreensível, mas não comprovam que a ação seja segura ou tenha manutenção ativa.

O fabricante continua responsável pelo suporte e pelos lançamentos. Mantenha um registro de alterações ou notas de lançamento, teste os ambientes de executor compatíveis e comunique alterações incompatíveis. Analise problemas e relatórios de segurança. Uma listagem no Marketplace pode atrair usuários que não conseguem inspecionar todos os detalhes da implementação antes de usar a ação. Por isso, restrinja as permissões e documente o acesso à rede, as entradas, as saídas e os efeitos colaterais. Evite embutir credenciais de longa duração. Se a ação precisar de acesso à nuvem, prefira um modelo de federação com credenciais de curta duração, quando disponível, e permita que o repositório consumidor forneça seu próprio contexto de autorização.

### Comparação dos modelos

| Modelo | Público adequado | Principal consideração operacional |
|---|---|---|
| Ação em repositório privado | Equipes internas controladas | Configure a visibilidade e o acesso de cada consumidor |
| Ação em repositório público | Qualquer pessoa com acesso ao conteúdo público do GitHub | O código-fonte pode ser inspecionado publicamente; publique referências estáveis e documentação |
| Listagem no Marketplace | Usuários externos que procuram uma ação pública elegível | A listagem tem requisitos e cria uma expectativa contínua de suporte |

Essas opções nem sempre são excludentes. Uma ação pública também pode ter uma listagem no Marketplace. Uma ação privada pode ser compartilhada dentro de uma empresa sem listagem pública. A equipe deve escolher o modelo mais restrito que ainda atenda ao público pretendido e documentar como os consumidores podem obtê-la e atualizá-la.

## Como funciona na prática

A equipe da plataforma divide a solicitação de acordo com o público. A ação interna de rótulos permanece em um repositório privado da organização. Os administradores da organização confirmam que os repositórios autorizados podem acessar o código-fonte e que a política de fluxos de trabalho permite a referência à ação. A equipe fornece aos fluxos de trabalho consumidores uma referência versionada e testa o acesso em um repositório representativo antes da implantação. Ela evita usar a ramificação padrão em produção, pois isso torna as atualizações implícitas.

Para as equipes parceiras que devem inspecionar a implementação, mas não precisam de código exclusivo da empresa, a equipe publica um repositório público separado para a ação. Ele inclui um `action.yml` na raiz, exemplos de uso, testes e notas de lançamento. Antes de torná-lo público, a equipe verifica se há segredos e endpoints internos no repositório. Ela cria uma tag para o lançamento inicial e registra o SHA completo de commit correspondente para consumidores que precisam fixar uma revisão imutável. A atualização da ação envolve uma alteração de código revisada, testes, um novo lançamento e uma comunicação aos consumidores.

Para facilitar a descoberta por um público amplo, a equipe envia a ação pública elegível ao Marketplace. Ela confirma que os metadados estão na raiz e preenche os detalhes da listagem. Após a publicação, a equipe acompanha os problemas e os lançamentos. Os usuários podem descobrir a ação no Marketplace, mas o fluxo de trabalho ainda referencia o repositório e a versão ou o commit escolhido. A descoberta pelo Marketplace não elimina a necessidade de analisar permissões, código-fonte e alterações.

Um arquivo útil de metadados do repositório tem nome e descrição claros, entradas tipadas, saídas declaradas quando apropriado e uma declaração do ambiente de execução compatível. Ele não deve solicitar um token, a menos que a tarefa precise dele. Se precisar, explique as permissões mínimas necessárias e se o chamador pode fornecer um token com escopo mais restrito. Não use um selo do Marketplace como substituto de uma análise de segurança. Antes da adoção, a organização consumidora pode analisar os mantenedores, o código-fonte, as permissões, o histórico de lançamentos e o comportamento das dependências.

O processo de lançamento deve preservar a compatibilidade. Para uma correção que não cause incompatibilidade, publique uma nova referência de nível de patch conforme a política declarada pelo projeto. Para uma alteração de comportamento que exija mudanças por parte do consumidor, documente a migração e forneça uma nova referência principal. Os consumidores decidem quando atualizar, por isso referências imutáveis e notas de lançamento claras são importantes. Uma ação privada interna pode usar uma implantação coordenada, mas a equipe proprietária ainda precisa saber quais repositórios adotaram a alteração.

Durante um incidente, identifique a referência exata da ação usada pela execução com falha. Apenas o nome no Marketplace não basta para reconstruir qual código foi executado. O arquivo do fluxo de trabalho e os metadados da execução identificam o repositório e a referência. Se uma tag tiver sido movida, uma referência ao commit completo fornece um registro mais confiável da revisão do código. Mantenha um registro das referências aprovadas para fluxos de trabalho críticos de implantação e analise alterações inesperadas antes de executar novamente.

:::predict Evidência: as equipes internas precisam da action, alguns repositórios de parceiros precisam de acesso controlado e clientes sem relação devem descobrir uma ferramenta reutilizável separada; a action contém dependências exclusivas da empresa. Qual decisão de distribuição mantém explícitos os limites de cada público?
Resposta: use um repositório privado com acesso aprovado para consumidores internos e selecionados; publique uma action pública separada somente se o código e as dependências forem adequados ao acesso amplo. Uma listagem no Marketplace não concede acesso a dependências privadas.
:::

:::warning Armadilhas comuns
- **Presumir que o Marketplace é obrigatório para a reutilização.** Uma referência de repositório pode permitir a reutilização sem uma listagem no Marketplace.
- **Tratar um repositório privado como automaticamente acessível.** Verifique explicitamente a política da organização e o acesso do consumidor.
- **Publicar material interno em um repositório público de ação.** Analise o código-fonte, os exemplos, os endpoints e o histórico em busca de informações confidenciais.
- **Colocar os metadados apenas em um subdiretório e esperar uma listagem automática no Marketplace.** Ao seguir o processo do Marketplace, coloque os metadados da listagem na raiz do repositório.
- **Usar uma referência flutuante para uma dependência controlada em produção.** Siga a política de fixação do consumidor e registre a revisão selecionada.
- **Acreditar que uma listagem no Marketplace certifica a segurança.** Analise o código, as permissões, os mantenedores, as dependências e o histórico de lançamentos.
:::

:::exam-lens Foco no exame
- Associe um repositório privado à reutilização interna controlada e valide o acesso do consumidor.
- Reconheça que um repositório público expõe o código-fonte a um público amplo.
- Diferencie a hospedagem de ações públicas da descoberta pelo Marketplace.
- Identifique o requisito de metadados na raiz para publicar no Marketplace.
- Explique por que a publicação ainda exige controle de versões, documentação e manutenção.
:::

## Resumo

- Escolha a distribuição com base nos consumidores pretendidos e na visibilidade do código-fonte.
- Ações privadas exigem configuração explícita de acesso para os repositórios consumidores.
- Uma ação pública pode ser reutilizada sem aparecer no Marketplace.
- O Marketplace facilita a descoberta de ações públicas elegíveis e tem requisitos para o repositório e os metadados.
- Referências estáveis, notas de lançamento, testes e suporte continuam sendo responsabilidade do fabricante.
