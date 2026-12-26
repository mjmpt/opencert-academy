---
id: awsscs-l-029
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-data-5.1
lang: pt-br
title: Imponha TLS nos limites de serviços públicos
summary: Selecione e valide controles de TLS nos limites do Amazon S3 e do Application Load Balancer.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/UsingEncryptionInTransit.html
  title: Protecting data in transit with encryption (Amazon S3)
  checked: '2026-12-13'
  expect:
  - HTTP transmits data in plain text
  - aws:SecureTransport
- url: https://docs.aws.amazon.com/elasticloadbalancing/latest/application/describe-ssl-policies.html
  title: Security policies for your Application Load Balancer
  checked: '2026-12-13'
  expect:
  - An HTTPS listener requires a security policy
  - An HTTPS listener requires a security policy.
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
Uma equipe de análise de dados de saúde recebe uploads de parceiros no Amazon S3 e disponibiliza um portal administrativo por meio de um Application Load Balancer (ALB). Uma auditoria constata que uma integração ainda envia solicitações HTTP e que o ALB tem políticas de TLS inconsistentes entre ambientes. A equipe precisa rejeitar solicitações não criptografadas ao S3 e usar uma política deliberada para o listener, mantendo um caminho avaliado para clientes antigos.
:::

## O que você precisa saber

### O TLS protege uma conexão, não todas as rotas automaticamente

O Transport Layer Security (TLS) criptografa o tráfego entre dois endpoints e ajuda a protegê-lo contra espionagem e modificação durante o trânsito. O Amazon S3 aceita HTTP e HTTPS. HTTP é texto simples, portanto, enviar um objeto confidencial por HTTP expõe seu conteúdo a observadores da rede. HTTPS usa TLS. A AWS documenta suporte a TLS 1.2 e TLS 1.3 nos endpoints da API do S3, com a exceção indicada de que TLS 1.3 não é compatível com Multi-Region Access Points. O cliente e o endpoint negociam um protocolo e uma cifra compatíveis com ambos. Um endpoint seguro não obriga todos os clientes a usá-lo: um aplicativo ainda pode escolher uma URL HTTP, a menos que uma política de recursos bloqueie essa solicitação.

Um modelo de controle útil tem três verificações. Primeiro, escolha um endpoint compatível com TLS. Segundo, exija as propriedades de transporte que correspondem à política da organização. Terceiro, observe as conexões reais e corrija os clientes incompatíveis. Uma URL segura no código-fonte ajuda, mas não comprova que todos os chamadores a usam. A aplicação da política protege o recurso mesmo quando um cliente está configurado incorretamente.

### Condições da política do bucket

O S3 é compatível com a chave de condição global `aws:SecureTransport`, que avalia se a solicitação usou HTTPS. Uma política de bucket pode negar explicitamente solicitações quando esse valor é falso. Isso verifica a segurança do transporte sem restringir a versão específica do TLS. Se a política exigir um protocolo mínimo, a chave de condição do S3 `s3:TlsVersion` pode realizar uma comparação numérica. Esses controles respondem a perguntas diferentes: SecureTransport verifica se TLS está sendo usado; TlsVersion verifica qual versão foi negociada.

A negação explícita é útil operacionalmente porque prevalece sobre uma permissão correspondente. Aplique a instrução ao ARN do bucket e ao padrão de ARN dos objetos para cobrir, conforme pretendido, operações no nível do bucket e dos objetos. Valide o escopo da política e teste os clientes esperados em um bucket que não seja de produção. Uma política acidental que nega todas as solicitações pode interromper a ingestão e a recuperação, portanto, mantenha um caminho de recuperação por meio de administração autorizada.

### Política do listener e compatibilidade dos clientes

Um listener HTTPS do ALB exige uma política de segurança. Uma política define os protocolos e as cifras compatíveis para a negociação de TLS entre o cliente e o load balancer. O cliente e o listener negociam com base nos conjuntos compatíveis com ambos. O console e os métodos de implantação de infraestrutura podem selecionar padrões diferentes quando você omite a política; por isso, revise explicitamente a política na configuração, em vez de presumir que todos os ambientes receberam o mesmo padrão. A AWS não oferece suporte a políticas de segurança personalizadas para Application Load Balancers; escolha uma política gerenciada compatível.

Uma política restritiva pode atender a um requisito de conformidade, mas rejeitar clientes legados. Use os logs de conexão ou de acesso do ALB para identificar detalhes do protocolo negociado e, em seguida, faça o inventário dos clientes antes de tornar a política mais rigorosa. A decisão deve considerar o protocolo mínimo exigido, a compatibilidade dos clientes e o padrão organizacional. Mantenha distintas as conexões entre o cliente e o load balancer e entre o load balancer e o backend. A seleção de uma política do listener controla a negociação na conexão de entrada; as conexões de backend seguem o comportamento documentado pela AWS com base na política selecionada para o listener e não podem ser escolhidas de forma independente da mesma maneira.

| Controle | O que verifica | Uso operacional |
|---|---|---|
| `aws:SecureTransport` | Solicitação HTTPS versus não HTTPS | Negar solicitações S3 em texto simples |
| `s3:TlsVersion` | Versão do TLS negociada | Impor uma versão mínima do protocolo |
| Política de segurança do ALB | Protocolos e cifras para a negociação do listener | Padronizar a compatibilidade HTTPS de entrada |
| Logs de conexão ou de acesso | Protocolo efetivamente negociado | Identificar clientes antes de uma alteração na política |

## Como funciona na prática

Para o bucket de uploads, inclua uma negação explícita na política do bucket. Preserve as permissões existentes de privilégio mínimo e adicione a negação em uma instrução separada. Por exemplo, a lógica da política é:

```json
{
  "Effect": "Deny",
  "Principal": "*",
  "Action": "s3:*",
  "Resource": ["arn:aws:s3:::partner-ingest", "arn:aws:s3:::partner-ingest/*"],
  "Condition": {"Bool": {"aws:SecureTransport": "false"}}
}
```

Essa instrução bloqueia HTTP independentemente de uma permissão mais ampla. Em um teste controlado, envie uma solicitação HTTPS usando a função normal do aplicativo e confirme que ela é bem-sucedida. Em seguida, teste uma solicitação HTTP com a mesma identidade e confirme que ela é negada. Evite colocar credenciais reais no histórico de comandos ou na saída de chamados. Se uma versão mínima for necessária, use a chave de condição documentada `s3:TlsVersion` e verifique o limite escolhido em relação a todos os clientes compatíveis antes da implantação em produção.

Para o portal, defina o listener HTTPS do ALB e configure explicitamente uma política de segurança aprovada no modelo de implantação. Inspecione os protocolos compatíveis das políticas usando a API do ELB ao avaliar as opções:

```sh
aws elbv2 describe-ssl-policies \
  --names ELBSecurityPolicy-TLS13-1-2-Res-2021-06
```

O comando retorna informações sobre os protocolos e as cifras da política. Compare essa saída com a linha de base de conformidade e o inventário de clientes do aplicativo. Ative os logs apropriados antes de uma alteração gradual. Comece com um listener de teste ou um ambiente de baixo risco, verifique se as conexões dos clientes compatíveis são bem-sucedidas e inspecione os relatórios de falha no handshake. Uma falha pode resultar do suporte a protocolos do cliente, da configuração de confiança ou do caminho de rede; por isso, correlacione o horário e a origem antes de atribuí-la à política.

Durante a janela de alteração, implante a política de forma consistente em cada ambiente, verifique a configuração do listener após a implantação e faça uma solicitação TLS real de um cliente aprovado. Confirme também se o nome do host do certificado e a cadeia de confiança são validados; a criptografia TLS sem a validação correta da identidade não comprova que o cliente chegou ao serviço pretendido. Monitore os erros do aplicativo e os resultados dos handshakes. Mantenha a configuração anterior disponível para reversão, sujeita à aprovação de segurança.

:::predict Verificação de evidências: A política do S3 rejeita HTTP, enquanto os registros do ALB mostram clientes negociando protocolos diferentes em dois ambientes. O que a equipe deve verificar antes de padronizar os listeners?
Mantenha a negação de HTTP no S3 e faça um inventário separado dos protocolos negociados pelos clientes do ALB usando as evidências de conexão disponíveis. Selecione uma política de segurança gerenciada e aprovada para o listener que atenda ao requisito mínimo, teste gradualmente os clientes compatíveis e verifique em cada ambiente a política configurada e a validação bem-sucedida da identidade TLS.
:::

```oca-lab
{
  "id": "awsscs-029-tls-rollout",
  "type": "branch",
  "title": "Revisar a implantação de uma política TLS",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "O S3 rejeita solicitações sem criptografia, mas os clientes do ALB negociam protocolos diferentes entre ambientes. O que a equipe deve fazer antes da implantação?",
      "choices": [
        {
          "label": "Usar evidências de conexão para inventariar os clientes e, em seguida, selecionar e implantar gradualmente uma política aprovada para o listener.",
          "verdict": "best",
          "outcome": "A equipe pode verificar a compatibilidade e aplicar uma política consistente com base em evidências.",
          "explain": "Uma alteração gradual identifica clientes que podem falhar com a política de protocolo escolhida.",
          "next": "second"
        },
        {
          "label": "Usar a negociação bem-sucedida de um ambiente para aprovar todos os clientes.",
          "verdict": "avoid",
          "outcome": "Outros clientes aprovados podem falhar durante a implantação.",
          "explain": "Os clientes dos dois ambientes negociam protocolos diferentes. Valide cada cliente necessário em relação à política proposta para o listener."
        }
      ]
    },
    "second": {
      "prompt": "Um cliente aprovado falha depois da alteração do listener. O que o operador deve verificar primeiro?",
      "choices": [
        {
          "label": "Reverter permanentemente todos os listeners antes de examinar a conexão que falhou.",
          "verdict": "avoid",
          "outcome": "O problema de compatibilidade continua sem explicação.",
          "explain": "Uma reversão emergencial pode restaurar o serviço, mas uma decisão permanente exige evidências sobre o cliente e a política que causaram a falha."
        },
        {
          "label": "Verificar o suporte do cliente aos protocolos negociados, a validação do certificado e a política do listener realmente implantada.",
          "verdict": "best",
          "outcome": "O operador pode isolar as evidências de compatibilidade ou configuração antes de decidir a correção.",
          "explain": "Uma falha de handshake pode ter várias causas. Verifique o cliente e as configurações implantadas do listener."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- **Presumir que HTTPS é obrigatório porque o endpoint é compatível com ele.** Adicione uma negação na política para solicitações em texto simples.
- **Confundir aplicação de segurança do transporte com protocolos mínimos.** Use `aws:SecureTransport` para exigir somente HTTPS e `s3:TlsVersion` para definir um limite de versão.
- **Confiar em um padrão implícito do ALB.** Defina e revise explicitamente a política do listener em todos os métodos de implantação.
- **Alterar a política antes de identificar os clientes.** Use evidências de conexão e uma implantação gradual para descobrir lacunas de compatibilidade.
- **Tratar as conexões de entrada e de backend como uma única negociação TLS.** Revise cada conexão e o comportamento documentado do backend do ALB.
:::

:::exam-lens Foco no exame
- Escolher entre exigir somente HTTPS e definir uma condição de versão mínima do TLS.
- Identificar o papel de uma política de segurança do ALB na negociação de protocolos e cifras.
- Usar evidências de conexão para gerenciar a compatibilidade antes de tornar uma política mais rigorosa.
- Distinguir a proteção entre cliente e load balancer dos controles entre serviços.
:::

## Resumo

- O S3 é compatível com HTTP e HTTPS, portanto, a política de recursos pode impor criptografia em trânsito.
- `aws:SecureTransport` verifica o uso de HTTPS; `s3:TlsVersion` verifica uma versão negociada.
- Listeners HTTPS do ALB exigem uma política de segurança que determina os protocolos e as cifras compatíveis.
- Os logs revelam o comportamento dos clientes e dão suporte a uma migração gradual da política.
- Valide identidade, escopo, compatibilidade e reversão antes de uma alteração em produção.

Um registro de revisão útil inclui o nome da política escolhida, a justificativa de como ela atende à linha de base, os grupos de clientes testados e as evidências analisadas após a implantação. Registre as exceções com um responsável e uma data de expiração ou reavaliação. Isso evita que uma permissão temporária para compatibilidade se torne uma redução permanente e não documentada. Quando um cliente não puder oferecer suporte à política exigida, isole a exceção e planeje a correção em vez de enfraquecer todos os listeners. Revise o inventário quando os aplicativos ou as integrações de parceiros mudarem.
