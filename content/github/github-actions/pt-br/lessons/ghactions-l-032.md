---
id: ghactions-l-032
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-enterprise-7
lang: pt-br
title: Consumir e administrar com segurança a configuração de workflows
summary: Referencie secrets e variáveis nos contextos de workflow, restrinja seu uso e gerencie-os com endpoints da API REST autenticados.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/how-tos/write-workflows/choose-what-workflows-do/use-secrets
  title: Using secrets in GitHub Actions
  checked: '2026-12-13'
  expect:
  - use the secrets context to access secrets you've created in your repository
  - secrets are not passed to the runner when a workflow is triggered from a fork
- url: https://docs.github.com/en/rest/actions/secrets
  title: REST API endpoints for GitHub Actions Secrets
  checked: '2026-12-13'
  expect:
  - Lists all secrets available in an organization without revealing their encrypted values
  - Encrypt your secret using LibSodium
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
Um workflow de release implanta um pacote assinado em um ambiente de repositório. A equipe migrou de um token de repositório para um secret de ambiente de produção e agora quer automatizar o inventário de secrets em uma organização. Uma alteração recente no workflow também imprimiu um token não definido como uma string vazia, então os responsáveis pela manutenção precisam entender o acesso aos contextos, a disponibilidade e as limitações da API antes de alterar o pipeline.
:::

## O que você precisa saber

### Referencie valores no contexto correto

Os workflows referenciam secrets com o contexto `secrets` e variáveis de configuração com o contexto `vars`. O valor pode ser atribuído a uma entrada de ação ou a uma variável de ambiente. Passar um valor por uma variável de ambiente mantém a expressão separada do texto do comando do shell e facilita identificar a etapa que o recebe durante uma revisão. Isso não sanitiza um script inseguro nem remove a capacidade do processo que recebe o valor de divulgá-lo.

Use o menor escopo prático. Um token necessário apenas para o comando de publicação não deve ser colocado no escopo do workflow ou do job se etapas não relacionadas não precisarem dele. Mantenha o valor fora dos argumentos da linha de comando, onde listagens de processos ou logs podem expô-lo. Não o grave em um artefato gerado, cache, resumo do job ou saída de depuração. Um secret é uma credencial, não uma configuração comum.

O GitHub não fornece secrets a workflows acionados por repositórios bifurcados da mesma forma que os fornece a workflows de repositórios confiáveis. Um workflow não deve presumir que um secret existe apenas porque a expressão é sintaticamente válida. Quando um secret não está definido ou está indisponível, sua expressão é avaliada como uma string vazia. Valide a configuração necessária sem imprimi-la e interrompa a execução antes que um comando de implantação possa prosseguir com uma credencial vazia.

### Entenda o momento de avaliação dos contextos e as condições

O GitHub avalia expressões nos campos do workflow e disponibiliza valores para as etapas do executor de acordo com as regras de contexto de cada campo. Um valor usado em uma etapa `run` pode ser atribuído por meio de `env` e, em seguida, consumido como uma variável do shell. Evite inserir diretamente texto não confiável de eventos no código-fonte do shell. Secrets não devem ser usados para armazenar entradas de usuário, e os valores de entrada devem ser validados separadamente.

Variáveis aceitam valores não confidenciais e podem ser acessadas com `vars.NAME`. A precedência das variáveis de configuração depende do escopo. Variáveis no nível do ambiente ficam disponíveis para o executor depois que o job começa a ser executado, portanto não substituem valores em campos do workflow avaliados anteriormente. Em workflows reutilizáveis, são usadas as variáveis do repositório chamador; variáveis definidas apenas no repositório do workflow chamado não ficam automaticamente disponíveis para o chamador. Verifique onde o workflow é executado e qual contexto fornece um valor.

### Gerencie o inventário pela API REST

A API REST do GitHub para Actions oferece suporte à listagem, criação, atualização e exclusão de secrets nos escopos de organização, repositório e ambiente. As respostas de listagem fornecem metadados, como nome e marcas de data e hora, mas não o valor original do secret em texto simples. Uma atualização de secret de organização exige um valor criptografado e um identificador de chave, além de uma opção de visibilidade. A API usa criptografia de chave pública LibSodium para os valores de secrets. Os endpoints de secrets de ambiente e repositório também exigem dados de criptografia.

Essas APIs gerenciam configurações; elas não revelam um secret armazenado para backup. Se um sistema de automação precisar rotacionar uma credencial, ele deverá obter a nova credencial da fonte aprovada, criptografá-la com a chave pública do GitHub e enviar uma atualização. Uma resposta de sucesso não comprova que o workflow pretendido pode usar o valor. Valide o acesso com um workflow controlado que verifique a presença sem exibir o secret.

Para secrets de organização, a visibilidade pode ser `all`, `private` ou `selected`. Com `selected`, forneça os IDs dos repositórios autorizados a acessar o secret. Um processo de inventário também deve revisar a lista de repositórios selecionados, pois listar apenas os nomes dos secrets não define os limites de exposição. As chamadas à API exigem um token com autorização apropriada. Conceda somente as permissões de API necessárias para o escopo e a operação específicos.

| Operação | O que a API pode determinar | O que ela não pode determinar sozinha |
|---|---|---|
| Listar secrets | Nomes e metadados dos secrets acessíveis | O valor armazenado em texto simples |
| Atualizar um secret | Que um novo valor criptografado foi aceito para um escopo | Que é seguro fornecer esse valor a um workflow |
| Definir a visibilidade da organização | Qual modo de acesso a repositórios foi solicitado | Que cada repositório autorizado tem código de workflow confiável |
| Listar variáveis | Nomes de configuração e valores disponíveis para o chamador | Se é seguro publicar um valor nos logs |

## Como funciona na prática

O workflow de release tem como alvo um ambiente protegido e passa o token apenas para a etapa de publicação. Ele verifica se o token está ausente sem incluir seu valor na saída. O comando de implantação recebe o token no ambiente do processo. Antes de habilitar o workflow de release, a equipe revisa o script, as permissões do job e as regras do ambiente.

```yaml
jobs:
  release:
    runs-on: ubuntu-latest
    environment: production
    steps:
      - name: Publish signed package
        env:
          RELEASE_TOKEN: ${{ secrets.RELEASE_TOKEN }}
          PACKAGE_NAME: ${{ vars.PACKAGE_NAME }}
        shell: bash
        run: |
          if [[ -z "$RELEASE_TOKEN" ]]; then
            echo "Required release credential is unavailable" >&2
            exit 1
          fi
          ./scripts/publish "$PACKAGE_NAME"
```

O script deve ler a credencial do ambiente ou de uma interface de credenciais compatível. Ele não deve imprimir o conteúdo do ambiente. Uma verificação de valor vazio detecta a ausência de configuração, mas não comprova que um token é válido. Uma release controlada ou uma verificação de integridade da API pode confirmar que a credencial funciona sem exibi-la.

Para o inventário, um administrador pode usar uma solicitação autenticada para listar os metadados dos secrets da organização. Uma automação que atualiza um secret primeiro obtém a chave pública da organização, criptografa o novo valor com o método LibSodium documentado e envia o valor criptografado e o ID da chave. A solicitação de atualização também define a visibilidade dos repositórios. Armazene a credencial da automação em um executor seguro ou serviço externo de credenciais, não no repositório administrado. Registre o nome do secret, o escopo, os repositórios autorizados, o responsável e a data de rotação em um inventário com acesso controlado, mas nunca registre o valor.

Após alterar o escopo, revise um workflow de teste em um repositório autorizado e em um repositório que não deveria ter acesso. Confirme que a etapa de implantação recebe um valor apenas no ambiente pretendido. Mantenha as credenciais fora dos logs do workflow e remova o acesso quando um repositório for arquivado ou deixar de implantar.

### Mantenha um inventário sem expor valores

Tarefas administrativas devem distinguir metadados de material secreto. Uma operação de listagem pode ajudar uma pessoa proprietária a confirmar nomes, visibilidade e horários de atualização sem recuperar valores de credenciais. Um workflow de rotação precisa de uma identidade administrativa confiável, um método de criptografia revisado e um escopo restrito de repositórios. Mantenha essa identidade fora dos repositórios que ela administra para que o comprometimento de um workflow não exponha facilmente tanto a automação quanto sua autoridade. Registre as alterações em um inventário com acesso controlado, incluindo a pessoa responsável pelo negócio e a próxima data de revisão.

Quando um valor parecer ausente em um job, verifique primeiro se o job declara o ambiente esperado e se as regras de proteção foram concluídas. Depois confirme se o segredo ou a variável existe no escopo pretendido e se o chamador pode usá-lo. Um valor vazio pode indicar escopo ou tempo, não necessariamente uma credencial inválida. Para um segredo, teste a validade por uma operação controlada que não o imprima. Para uma variável, inspecione com cuidado a configuração resolvida e não sensível, pois ela pode aparecer nos logs.

Uma implantação segura testa o acesso positivo e negativo. Em um repositório aprovado, confirme que o job pretendido recebe a configuração esperada após o gate do ambiente. Em um repositório que não deve ter acesso, confirme que o valor está indisponível. Para um ambiente de produção, exercite os comportamentos de aprovação e rejeição com uma alteração de baixo risco. Remova entradas obsoletas após a migração dos consumidores e coordene a rotação de credenciais com a pessoa responsável pelo serviço para revogar o valor antigo depois de validar o novo.

:::predict Evidência: o job `production` declara `environment: production`, mas seu log informa que a credencial está indisponível antes da aprovação das pessoas revisoras; o segredo do ambiente existe e o job de build não tem ambiente. O que o operador deve verificar em seguida?
Resposta: verifique o estado de proteção do ambiente e se o job já passou pelo gate. Não copie a credencial para um segredo do repositório; o escopo de ambiente pretendido só deve ficar disponível quando suas regras permitirem que o job prossiga.
:::

```oca-lab
{
  "id": "ghactions-l-032-config-scope",
  "type": "branch",
  "title": "Rastreie o escopo da configuração com segurança",
  "prompt": "Use o registro sintético de implantação para separar um problema de limite de acesso de um problema de validade da credencial.",
  "start": "scope",
  "nodes": {
    "scope": {
      "prompt": "O ambiente `production` exige uma pessoa revisora. O job de release declara esse ambiente e está aguardando; o segredo do ambiente está presente. O que deve acontecer em seguida?",
      "choices": [
        {
          "label": "Mantenha o segredo no ambiente e aguarde a aprovação configurada antes que o job de release o use.",
          "verdict": "best",
          "outcome": "A credencial permanece vinculada ao limite de implantação pretendido.",
          "explain": "O estado de espera é compatível com o gate de ambiente configurado.",
          "next": "inventory"
        },
        {
          "label": "Copiar o segredo de produção para o escopo da organização para que todos os builds possam lê-lo imediatamente.",
          "verdict": "avoid",
          "outcome": "Repositórios e jobs sem relação podem ganhar acesso desnecessário à credencial.",
          "explain": "Ampliar o escopo não resolve um gate de aprovação e expande a exposição."
        }
      ]
    },
    "inventory": {
      "prompt": "A release foi aprovada, mas uma solicitação posterior informa um valor vazio. O inventário de segredos lista apenas o nome e o repositório está selecionado para acesso da organização. Qual verificação é mais útil?",
      "choices": [
        {
          "label": "Imprimir todas as variáveis de ambiente do processo e copiar o valor do segredo para o ticket para comparação.",
          "verdict": "avoid",
          "outcome": "O diagnóstico cria uma nova exposição da credencial.",
          "explain": "Use uma verificação de validade controlada e registre metadados, nunca o segredo em si."
        },
        {
          "label": "Confirme que o job declara o ambiente pretendido e passou pelas regras de proteção; depois teste a credencial sem imprimi-la.",
          "verdict": "best",
          "outcome": "O operador verifica as condições de disponibilidade antes da validade da credencial.",
          "explain": "As evidências de metadados e escopo não justificam expor o valor do segredo."
        }
      ]
    }
  }
}
```

:::warning Erros comuns
- **Exibir um secret para confirmar que ele existe.** Verifique apenas se está vazio e nunca imprima o valor nem variantes transformadas.
- **Presumir que uma atualização bem-sucedida da API comprova o acesso em tempo de execução.** Verifique com um workflow mínimo no repositório e escopo pretendidos.
- **Esperar que operações de listagem da REST retornem valores de secrets.** As respostas da API expõem metadados, não texto simples recuperável.
- **Usar um secret de organização com visibilidade ampla por conveniência.** Use o acesso a repositórios selecionados quando apenas repositórios específicos precisarem dele.
- **Passar uma credencial a todas as etapas de um job.** Restrinja o escopo à etapa que precisa dela e reduza o código que pode lê-la.
- **Tratar uma expressão não definida como uma credencial utilizável.** Um secret indisponível pode ser avaliado como uma string vazia. Valide a presença obrigatória e interrompa a execução com segurança.
:::

:::exam-lens Foco no exame
- Use os contextos `secrets` e `vars` para seus respectivos tipos de valor.
- Reconheça que secrets indisponíveis podem ser avaliados como strings vazias e têm uso restrito em workflows acionados por bifurcações.
- Descreva o processo de atualização criptografada da API REST de secrets e o comportamento de listagem que retorna apenas metadados.
- Escolha deliberadamente a visibilidade da organização e o acesso a repositórios selecionados.
- Verifique o uso em tempo de execução sem imprimir credenciais.
:::

## Resumo

- Referencie valores confidenciais com `secrets` e configurações não confidenciais com `vars`.
- Passe credenciais apenas à etapa que precisa delas e evite registrá-las em logs.
- Verifique a disponibilidade antes da implantação, pois um secret não definido pode ser vazio.
- As atualizações de secrets pela API REST usam valores criptografados e uma chave pública; os resultados de listagem não revelam texto simples.
- Secrets de organização podem ser limitados a repositórios selecionados.
- Valide o resultado com um workflow controlado e uma revisão de acesso.
