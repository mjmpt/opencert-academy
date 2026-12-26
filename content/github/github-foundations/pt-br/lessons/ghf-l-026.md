---
id: ghf-l-026
exam: github-foundations
objective_ids:
- ghf-6.1
lang: pt-br
title: Proteja o acesso à conta com 2FA e chaves de acesso
summary: Escolha e mantenha métodos de autenticação de dois fatores e chaves de acesso enquanto planeja a recuperação.
origin: ai-draft
sources:
- url: https://docs.github.com/en/authentication/securing-your-account-with-two-factor-authentication-2fa
  title: Securing your account with two-factor authentication (2FA) (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - You can set up your account on GitHub to require an authentication code in addition to your password when you sign in.
  - You can set up a variety of recovery methods to access your account if you lose your two-factor authentication credentials.
- url: https://docs.github.com/en/authentication/securing-your-account-with-two-factor-authentication-2fa/configuring-two-factor-authentication
  title: Configuring two-factor authentication (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Passkeys allow you to sign in securely to GitHub in your browser
  - passkeys satisfy both password and 2FA requirements
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Skills measured as of January 2026
---

:::brief Cenário
O engenheiro de versões de uma organização sem fins lucrativos tem uma conta do GitHub que pode publicar versões assinadas e administrar vários repositórios. O engenheiro ativou um aplicativo autenticador em um telefone que agora será substituído e pergunta se uma chave de acesso pode simplificar o início de sessão sem criar um risco de recuperação da conta. Você precisa explicar os fatores, as opções de inscrição e os preparativos para recuperação antes que o dispositivo antigo seja apagado.
:::

## O que você precisa saber

### A autenticação de dois fatores adiciona uma segunda prova

A autenticação de dois fatores, ou 2FA, exige uma prova adicional além da senha da conta ao iniciar sessão. O fator adicional pode ser um código de autenticação, uma chave de segurança, uma aprovação pelo GitHub Mobile ou outro método compatível. O objetivo é fazer com que uma senha roubada, por si só, não seja suficiente. Um segundo fator só ajuda quando o usuário o protege e ainda pode acessar um meio de recuperação.

O GitHub descreve várias formas de configurar a 2FA. Um aplicativo de senha de uso único baseada em tempo gera códigos. O GitHub Mobile pode aprovar um início de sessão. Uma chave de segurança física pode autenticar em um navegador compatível. O SMS é compatível apenas em determinados países, devido às limitações de entrega. O usuário deve selecionar métodos adequados ao seu modelo de ameaças e aos seus dispositivos e, em seguida, verificá-los antes de depender deles para acessar a conta.

### As chaves de acesso combinam os requisitos de início de sessão

Uma chave de acesso é um método de início de sessão do navegador associado a um autenticador, como um autenticador de plataforma ou uma chave de segurança compatível. A documentação do GitHub explica que, quando a 2FA está ativada, uma chave de acesso satisfaz os requisitos de senha e de 2FA, permitindo iniciar sessão em uma única etapa. Os autenticadores de plataforma podem incluir Windows Hello, Face ID ou Touch ID. A praticidade de uma chave de acesso não elimina a necessidade de planejar para a perda ou substituição do dispositivo.

A documentação de configuração do GitHub exige que a conta tenha configurado a 2FA por meio de um aplicativo móvel TOTP ou SMS antes de adicionar uma chave de acesso. O caminho nas configurações é Foto do perfil, Configurações, Senha e autenticação e, em seguida, Adicionar uma chave de acesso. Durante a configuração, pode ser solicitada a autenticação com a senha ou um método existente. Como os fluxos e os rótulos podem mudar, siga a página de configurações atual, em vez de uma captura de tela interna antiga.

### A recuperação faz parte da inscrição

Os códigos de recuperação e os métodos adicionais são importantes porque um autenticador pode ser perdido, danificado ou ficar indisponível durante uma viagem. O GitHub documenta métodos de recuperação e procedimentos de recuperação de conta. Guarde os códigos de recuperação em um local protegido e separado do dispositivo principal. Não os armazene em um repositório público, issue ou nota compartilhada sem proteção. Se a conta pertencer a uma organização, a perda de acesso também poderá impedir o trabalho nos repositórios, portanto o plano de recuperação tem consequências operacionais.

Ao trocar de telefone, primeiro confirme que o novo dispositivo pode gerar um código ou aprovar um início de sessão. Confirme um segundo método e os códigos de recuperação enquanto o método antigo ainda funciona. Em seguida, remova ou desative o autenticador antigo usando as configurações de segurança atuais da conta. Um usuário que exclui o aplicativo autenticador antes de confirmar o acesso pelo método substituto pode ser obrigado a recorrer à recuperação.

### A autenticação varia conforme o canal de acesso

O início de sessão no navegador solicita o método de 2FA configurado quando necessário. O acesso pela linha de comando usa seu próprio mecanismo de autenticação. Para operações Git por HTTPS, o GitHub exige um token de acesso pessoal no lugar da senha da conta. As operações SSH usam a chave SSH configurada; ativar a 2FA não altera esse fluxo de autenticação SSH. Não cole uma senha da conta em uma solicitação do Git nem trate a chave de acesso do navegador como uma chave SSH.

| Método | Uso típico | Consideração operacional |
|---|---|---|
| Aplicativo TOTP | Inserir um código gerado em um fluxo do navegador | Manter um método de backup ou recuperação testado |
| GitHub Mobile | Aprovar um início de sessão no navegador | O dispositivo móvel com sessão iniciada deve continuar disponível |
| Chave de segurança | Autenticar em um navegador compatível | Manter uma segunda chave ou uma opção de recuperação, quando viável |
| Chave de acesso | Iniciar sessão com um autenticador inscrito | Proteger o acesso ao dispositivo e planejar sua substituição |
| Token HTTPS ou chave SSH | Autenticar ferramentas Git/API | Gerenciar o ciclo de vida das credenciais separadamente da 2FA do navegador |

## Como funciona na prática

O engenheiro de versões ainda tem o telefone antigo e consegue iniciar sessão. Não deve começar excluindo o autenticador. Primeiro, deve abrir as áreas Configurações e Senha e autenticação da conta. Deve revisar os métodos de 2FA atuais e garantir que os códigos de recuperação estejam disponíveis. Se os códigos já tiverem sido baixados, deve verificar se estão armazenados no gerenciador de senhas aprovado ou em outro local com acesso restrito. Se necessário, deve gerar um novo conjunto, lembrando que a regeneração substitui o conjunto anterior.

Em seguida, deve configurar a 2FA no dispositivo substituto usando o método compatível. Se escolher um aplicativo TOTP, deve escanear o código QR exibido no aplicativo e inserir um código gerado para concluir o registro. A verificação do código confirma que o novo aplicativo tem a configuração compartilhada correta. Mantenha o dispositivo antigo ativo até que o novo método tenha sido testado. Se adicionar uma chave de acesso, siga a sequência de configuração atual do GitHub e conclua a solicitação do autenticador de plataforma ou da chave de segurança. O GitHub pode solicitar uma credencial existente para autorizar essa alteração.

Teste um novo início de sessão no navegador em uma sessão separada antes de desativar o telefone antigo. Confirme que o novo método funciona e verifique se os códigos de recuperação continuam acessíveis. Teste também o fluxo de publicação de versões separadamente. Se usar SSH, verifique a chave SSH implantada e seu escopo de acesso; a inscrição na 2FA do navegador não configura a autenticação pela linha de comando. Se usar HTTPS, confirme que o token aprovado está disponível por meio do gerenciador de credenciais da equipe, em vez de um arquivo de texto sem formatação.

Depois que as verificações forem aprovadas, remova o autenticador do telefone antigo ou revogue o acesso dele, conforme apropriado. Registre a data e a alteração do método no processo de acesso da organização, sem registrar segredos. Se o novo dispositivo falhar durante a configuração, mantenha o método atual funcionando e resolva o problema de inscrição antes de apagar o dispositivo antigo.

Em um incidente envolvendo um telefone perdido, use um método registrado que ainda esteja disponível ou um código de recuperação. Se nenhum estiver disponível, siga as instruções de recuperação de conta do GitHub. Os proprietários da organização não devem pedir ao usuário que envie códigos de recuperação pelo chat. Eles devem revisar a associação à organização e o acesso aos repositórios após a recuperação da conta, especialmente se houver indícios de que o dispositivo ou a sessão foi comprometido.

### Diagnóstico trabalhado: manter um caminho de recuperação funcional ao trocar de dispositivo

A pessoa engenheira ainda consegue entrar com o telefone antigo, então mantenha esse método funcional enquanto configura o substituto. Confirme que os códigos de recuperação estão disponíveis em um local protegido aprovado, configure o novo fator compatível e teste-o em uma sessão separada do navegador. Só retire o autenticador antigo depois que o novo acesso e o caminho de recuperação funcionarem. Gerar novos códigos de recuperação substitui o conjunto anterior, então atualize a cópia protegida se essa operação for necessária.

Depois, verifique separadamente as ferramentas do repositório. A inscrição em 2FA pelo navegador não configura autenticação SSH, e operações Git por HTTPS usam um token de acesso pessoal aprovado em vez da senha da conta. Não envie códigos de recuperação por chat nem os coloque em uma issue. Se a configuração do novo dispositivo falhar, mantenha o método antigo funcional e resolva a inscrição antes de apagar ou substituir o telefone.

:::predict Evidência: a pessoa engenheira ainda entra com o telefone antigo, mas não testou o autenticador substituto. O telefone está programado para ser restaurado hoje. Qual sequência reduz o risco de bloqueio?
Antes de restaurar o telefone antigo, confirme os códigos de recuperação protegidos, inscreva o método substituto e teste um novo acesso em uma sessão separada. Retire o autenticador antigo somente depois de confirmar o novo método e o caminho de recuperação. Se a configuração falhar, preserve o método funcional atual e resolva o problema primeiro.
:::

```oca-lab
{
  "id": "ghf-026-safe-authenticator-replacement",
  "type": "branch",
  "title": "Substituir um autenticador sem perder a recuperação",
  "prompt": "Caso sintético de conta: a pessoa engenheira de lançamento ainda consegue entrar com o telefone antigo, não testou o autenticador substituto e planeja restaurar o telefone antigo hoje. Escolha a primeira ação e depois a verificação segura de conclusão.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "O que deve acontecer antes de restaurar o telefone antigo?",
      "choices": [
        {
          "label": "Exclua o autenticador atual e confie na recuperação da conta se necessário.",
          "verdict": "avoid",
          "outcome": "Remover o único método testado antes de confirmar o acesso substituto pode causar bloqueio.",
          "explain": "Mantenha um método funcional durante a inscrição."
        },
        {
          "label": "Confirme os códigos de recuperação protegidos e inscreva o novo método enquanto o antigo ainda funciona.",
          "verdict": "best",
          "outcome": "O método atual permanece disponível enquanto o acesso substituto é estabelecido.",
          "explain": "A recuperação faz parte da inscrição, não é uma reflexão posterior.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "O que confirma que é seguro retirar o autenticador antigo?",
      "choices": [
        {
          "label": "Teste um novo acesso pelo navegador com o método novo e confirme que o caminho de recuperação continua acessível.",
          "verdict": "best",
          "outcome": "Um novo acesso bem-sucedido e uma opção de recuperação protegida reduzem o risco de bloqueio.",
          "explain": "Teste antes de remover o método antigo."
        },
        {
          "label": "Presuma que a configuração está concluída porque o dispositivo exibiu uma solicitação de passkey.",
          "verdict": "avoid",
          "outcome": "Ver uma solicitação não confirma inscrição nem acesso bem-sucedidos.",
          "explain": "Verifique o caminho real de acesso."
        }
      ]
    }
  }
}
```

:::warning Erros comuns
- **Remover primeiro o fator antigo.** Inscreva e teste o substituto antes de desativar um método que ainda funciona.
- **Tratar uma chave de acesso como plano de recuperação.** A perda do dispositivo ainda pode exigir um método de backup ou a recuperação da conta.
- **Guardar os códigos de recuperação junto ao dispositivo.** Armazene-os em um local protegido, com controles de acesso separados.
- **Confundir a 2FA do navegador com a autenticação do Git.** Use um token para HTTPS ou uma chave SSH para operações SSH.
- **Presumir que o SMS funciona em todos os lugares.** Verifique os países compatíveis e prefira um método confiável para a situação do usuário.
:::

:::exam-lens Foco do exame
- Explique como a 2FA adiciona uma prova além da senha.
- Reconheça os tipos de fator disponíveis e a função das chaves de acesso.
- Planeje a recuperação antes de substituir ou perder um dispositivo autenticador.
- Diferencie o início de sessão no navegador da autenticação por token HTTPS e SSH.
:::

## Resumo

- A 2FA faz com que uma senha, sozinha, não seja suficiente para iniciar sessão no navegador.
- Quando a 2FA está ativada, as chaves de acesso podem satisfazer os requisitos de senha e de 2FA.
- Os códigos de recuperação e os métodos alternativos devem ser verificados antes da substituição do dispositivo.
- Os métodos de segurança do navegador não substituem tokens HTTPS nem chaves SSH para o acesso pela linha de comando.
- Teste o novo acesso antes de remover o fator antigo.
