---
id: ghactions-l-040
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-secure-8
lang: pt-br
title: Verifique a procedência do artefato antes da implantação
summary: Crie uma atestação do artefato e exija uma identidade verificável antes de aceitar um artefato de release.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/security-for-github-actions/using-artifact-attestations/using-artifact-attestations-to-establish-provenance-for-builds
  title: Using artifact attestations to establish provenance for builds (GitHub)
  checked: '2026-12-13'
  expect:
  - Artifact attestations enable you to increase the supply chain security of your builds by establishing where and how your software was built
  - gh attestation verify
- url: https://docs.github.com/en/actions/security-for-github-actions/using-artifact-attestations/using-artifact-attestations-to-establish-provenance-for-builds#generating-artifact-attestations-for-binaries
  title: Generating artifact attestations for binaries (GitHub)
  checked: '2026-12-13'
  expect:
  - 'uses: actions/attest@v4'
  - 'id-token: write'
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
Um fabricante de software entrega um utilitário de linha de comando a um banco regional para instalação em servidores controlados. Uma soma de verificação confirma que o arquivo baixado corresponde ao resumo publicado pelo fabricante, mas o banco não consegue determinar qual fluxo de trabalho do repositório o produziu. Antes da aprovação da implantação, a equipe de release quer um vínculo verificável entre o artefato, seu repositório de origem e o processo de compilação.
:::

## O que você precisa saber

### Integridade e procedência respondem a perguntas diferentes

Um resumo, como SHA-256, pode detectar se os bytes foram alterados em relação a um resumo confiável. Ele não identifica quem compilou esses bytes nem qual revisão do código-fonte foi usada. Se um invasor substituir o artefato e o resumo no mesmo canal não confiável, comparar os dois não estabelece confiança. A procedência do artefato responde a outra pergunta: qual identidade do fluxo de trabalho e qual contexto de origem estão associados a esse artefato?

As atestações de artefatos do GitHub fornecem declarações assinadas sobre a procedência da compilação ou as propriedades do artefato. O fluxo de trabalho pode gerar uma atestação para um binário, uma imagem de contêiner ou um artefato compatível. Um verificador valida a atestação e pode restringir o repositório esperado ou outros atributos de identidade. Isso transforma a procedência em evidência que uma política de implantação pode avaliar. Ainda assim, isso não prova que o código-fonte está correto, que as dependências são seguras ou que a compilação não sofreu alterações maliciosas. Essas questões exigem revisão do código-fonte, controles de dependências e procedimentos de release protegidos.

### Permissões do fluxo de trabalho e o objeto atestado

A geração de atestações exige que o fluxo de trabalho obtenha um token de identidade e tenha permissão para gravar a atestação. Conceda somente as permissões necessárias ao trabalho, geralmente `id-token: write` e `attestations: write` para o fluxo de trabalho pertinente. Essas permissões não justificam conceder amplo acesso de gravação ao repositório. Defina as permissões no menor escopo prático e use um trabalho ou fluxo de trabalho separado quando isso deixar o limite mais claro.

A atestação deve descrever o artefato que será realmente distribuído. Um erro comum é atestar um arquivo e depois compilar novamente ou reempacotar um arquivo diferente para o release. Compile uma vez, identifique o caminho do artefato resultante, crie a atestação para esse objeto e publique esses mesmos bytes. Se um gerenciador de pacotes ou processo de release transformar o arquivo, ateste o produto final distribuível ou documente e verifique a relação entre o artefato de origem e o pacote.

A procedência da compilação inclui identidade e contexto da compilação. A verificação deve ir além da validade matemática da assinatura. Restrinja a verificação ao repositório, fluxo de trabalho e evento ou revisão do código-fonte esperados pela implantação. Uma atestação válida de um repositório público sem relação com o processo continua sem relação com o release aprovado pelo banco. A política do verificador deve especificar quais identidades são aceitáveis e falhar de forma segura quando faltar a evidência exigida.

### Verificação e tomada de decisão

A CLI do GitHub fornece `gh attestation verify` para verificar um artefato com base em atestações. Um comando pode indicar o artefato e o repositório esperado. O resultado bem-sucedido do comando deve ser interpretado de acordo com as opções de verificação e a saída da versão instalada da CLI. Incorpore a verificação a um trabalho de implantação protegido, antes de disponibilizar credenciais ou acesso à produção. Uma verificação manual feita após a implantação não impede que bytes não confiáveis cheguem ao ambiente.

Uma atestação é um elo de uma cadeia de evidências. Um processo de release sólido protege a ramificação de origem, revisa as alterações nos fluxos de trabalho, limita quem pode aprovar um ambiente, fixa ações externas e restringe credenciais de implantação. Assim, a declaração de procedência pode ajudar o destinatário a confirmar que o candidato veio do processo automatizado esperado. Se a identidade do fluxo de trabalho mudar inesperadamente, trate isso como uma violação da política de release, mesmo quando o hash do binário for conhecido.

Uma atestação só é útil quando o processo de release a cria para o objeto pretendido e um processo de implantação a verifica. Identifique o binário ou a imagem exatos produzidos pela compilação e passe esse objeto à etapa de atestação. Conceda ao trabalho somente as permissões necessárias para publicar a procedência, incluindo a permissão do token de identidade quando exigida. Mantenha separados os trabalhos de compilação e implantação quando essa separação ajudar a restringir o acesso. Durante a verificação, confirme se o objeto atestado é o artefato que será implantado, se a identidade do signatário corresponde ao repositório e ao fluxo de trabalho esperados e se a política de procedência aceita a revisão do código-fonte. Uma assinatura válida, por si só, não prova que o código-fonte era confiável nem que o artefato passou por todas as verificações exigidas. Configure a etapa de aprovação da implantação para falhar de forma segura quando não for possível recuperar ou validar a declaração. Documente como os operadores devem investigar uma atestação ausente, uma divergência no objeto atestado ou um signatário inesperado, sem substituir manualmente o artefato por outro.

## Como funciona na prática

Uma equipe compila o binário em um fluxo de trabalho de release, concede ao trabalho de atestação somente as permissões necessárias e carrega o arquivo como um artefato do fluxo de trabalho ou ativo do release. A etapa pertinente pode ser estruturada assim, com a versão da ação definida por um SHA de commit completo que tenha sido revisado:

```yaml
permissions:
  contents: read
  id-token: write
  attestations: write

steps:
  - name: Build release binary
    run: go build -o dist/agent ./cmd/agent
  - name: Attest build provenance
    uses: actions/attest-build-provenance@<reviewed-full-commit-sha>
    with:
      subject-path: dist/agent
```

O valor entre colchetes angulares é explicativo. Substitua-o por um SHA de commit completo revisado que atenda à política do repositório. O trabalho de compilação não deve expor chaves de assinatura de longa duração. A ação de atestação usa o mecanismo de identidade compatível com o fluxo de trabalho, e as permissões do fluxo de trabalho devem permitir sua operação. Mantenha os registros da compilação e da atestação junto ao registro do release.

Uma etapa de aprovação da implantação recupera o arquivo candidato exato e o verifica com base no repositório esperado:

```sh
gh attestation verify dist/agent -R acme/platform-agent
```

O exemplo pressupõe que a organização e o repositório sejam `acme/platform-agent`; ajuste-os para corresponder à origem real. A etapa deve parar quando a verificação falhar ou quando os campos de identidade exigidos não corresponderem. Evite criar um analisador personalizado que trate qualquer saída não vazia do verificador como sucesso. Use o código de saída da CLI e as restrições de verificação documentadas. Registre o resumo do artefato, a revisão do código-fonte, a execução do fluxo de trabalho e o resultado da verificação no registro da implantação.

Se uma verificação falhar, preserve o artefato e a saída do verificador para investigação. Determine se o arquivo foi alterado, se a atestação está ausente, se a restrição de identidade está incorreta ou se o artefato foi baixado de outra execução. Não dispense a etapa de aprovação apenas porque a soma de verificação corresponde. Se um release legítimo tiver sido compilado por um novo fluxo de trabalho, atualize a política de identidade da implantação por meio de revisão de código e execute novamente a verificação desse artefato.

| Evidência | Pergunta principal respondida | Limitação |
|---|---|---|
| Resumo criptográfico | Estes bytes permanecem inalterados em relação à fonte do resumo? | Não estabelece quem os compilou |
| Atestação do artefato | Que declarações assinadas de procedência ou outras alegações acompanham o artefato? | Não comprova a qualidade do código-fonte nem que seu comportamento seja benigno |
| Aprovação protegida da implantação | Quem autorizou a continuidade da implantação? | Não verifica de forma independente a origem do artefato |
| Revisão do código-fonte e verificações de dependências | As entradas da compilação foram revisadas e avaliadas? | Não garante a ausência de todos os defeitos |

### Diagnóstico guiado: verificar os bytes exatos que serão implantados

Um checksum e uma atestação respondem a perguntas diferentes. O digest pode mostrar se os bytes candidatos correspondem a um digest confiável, enquanto a atestação fornece claims assinadas de procedência sobre o artefato e o contexto de build. Nenhum deles, sozinho, comprova que a origem esteja correta ou segura. No cenário do banco, identifique o arquivo exato produzido pelo workflow de release e confirme que o gate de implantação verifica esse mesmo objeto e a identidade esperada do repositório.

Se a verificação informar incompatibilidade do objeto, pare antes da implantação e determine se o candidato foi transformado, reempacotado ou baixado de outra execução. Não ignore o gate porque o checksum corresponde. Registre o digest do artefato, a revisão de origem, a execução do workflow e o resultado do verificador para rastrear a release. Se uma identidade legítima do workflow mudou, atualize por meio de política revisada a identidade aceita e verifique novamente o candidato real.

:::predict Evidência: o banco baixa dist/agent de uma execução de release, mas gh attestation verify informa que o objeto atestado é um arquivo diferente, vindo de outra execução. O checksum do arquivo baixado corresponde a um digest nas notas da release. A implantação deve prosseguir?
Não. A correspondência do digest não comprova que o artefato veio do build esperado, e o objeto da atestação não corresponde ao candidato. Mantenha o gate de implantação fechado, identifique o artefato e a execução exatos e verifique uma atestação dos bytes e da identidade do repositório que serão efetivamente implantados.
:::

:::warning Armadilhas comuns
- **Tratar uma soma de verificação como prova de origem.** Valide a identidade da procedência além da integridade dos bytes.
- **Atestar um arquivo anterior ao empacotamento e implantar uma nova compilação feita depois.** Ataste o produto final distribuível ou verifique cada transformação.
- **Conceder permissões amplas ao token para fazer a atestação funcionar.** Restrinja as permissões do token às necessidades do trabalho de atestação.
- **Aceitar qualquer assinatura válida.** Restrinja a verificação ao repositório e à identidade de compilação esperados.
- **Verificar a procedência após a implantação.** Inclua a verificação na etapa de aprovação da implantação, antes de disponibilizar credenciais de produção.
- **Supor que a procedência garante código seguro.** Continue a revisão do código-fonte, a avaliação de dependências e a proteção dos fluxos de trabalho.
:::

:::exam-lens Foco do exame
- Diferencie verificações de integridade do artefato de procedência assinada da compilação.
- Identifique as permissões necessárias ao fluxo de trabalho de atestação e mantenha-as restritas.
- Escolha uma etapa de verificação que confira a identidade do repositório esperado.
- Explique por que o objeto atestado deve ser exatamente o artefato que será implantado.
:::

## Resumo

- Uma soma de verificação detecta alterações nos bytes em relação a um resumo confiável, mas não identifica quem compilou o artefato.
- As atestações associam artefatos a declarações assinadas de procedência.
- A verificação deve restringir a origem e a identidade do fluxo de trabalho esperadas.
- Gere e verifique evidências para o artefato exato que será implantado.
- A procedência complementa os controles de segurança do código-fonte, das dependências e dos fluxos de trabalho.
