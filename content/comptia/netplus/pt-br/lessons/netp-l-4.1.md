---
id: netp-l-4.1
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-4.1]
lang: pt-br
title: "Conceitos básicos de segurança de rede: CIA, autenticação, criptografia e segmentação"
summary: "As ideias de segurança por trás do projeto de rede: confidencialidade, integridade e disponibilidade, autenticação, autorização e contabilização, MFA, criptografia em trânsito e em repouso, PKI, menor privilégio, defesa em profundidade, segmentação, zero trust e conformidade."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/defense_in_depth
    title: "Defense in depth (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["defense"]
  - url: https://csrc.nist.gov/glossary/term/least_privilege
    title: "Least privilege (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["least privilege"]
  - url: https://csrc.nist.gov/pubs/sp/800/207/final
    title: "NIST SP 800-207, Zero Trust Architecture"
    checked: 2026-11-24
    expect: ["zero trust"]
  - url: https://csrc.nist.gov/glossary/term/multi_factor_authentication
    title: "Multi-factor authentication (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["authentication"]
  - url: https://www.rfc-editor.org/rfc/rfc8446
    title: "RFC 8446, The Transport Layer Security (TLS) Protocol Version 1.3"
    checked: 2026-11-24
    expect: ["transport layer security"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Senha administrativa compartilhada impede rastrear remoção de configuração
Um escritório de contabilidade com 60 funcionários tem uma rede plana: todos os PCs, impressoras, servidores e o Wi-Fi ficam em uma única sub-rede, todos usam a mesma senha de Wi-Fi, as contas administrativas são compartilhadas, e o servidor de arquivos dos clientes pode ser alcançado a partir do Wi-Fi de visitantes. O questionário de auditoria de um cliente pergunta como o escritório protege a confidencialidade e a integridade, quem pode acessar os arquivos dos clientes, como os acessos são registrados e se os dados são criptografados. O gerente do escritório pede ao consultor de TI uma explicação simples e um plano.
:::

## Aplicar tríade CIA, zero trust, MFA, segmentação e criptografia

### A tríade CIA

- **Confidencialidade**: somente pessoas autorizadas podem ler os dados. Ferramentas: criptografia, controle de acesso, segmentação.
- **Integridade**: os dados não são alterados sem detecção. Ferramentas: hash, assinaturas digitais, controle de mudanças.
- **Disponibilidade**: os sistemas e os dados estão lá quando necessário. Ferramentas: redundância, backups, proteção contra DDoS, aplicação de correções.

As decisões de segurança muitas vezes trocam um item pelo outro; por exemplo, controles mais fortes podem tornar o acesso mais lento.

### AAA

- **Autenticação**: provar quem você é (senha, certificado, token, biometria).
- **Autorização**: o que você pode fazer depois de autenticado (papéis, grupos, permissões).
- **Contabilização (accounting)**: registrar o que você fez (logs, registros de sessão).

Os dispositivos de rede usam servidores AAA centrais: **RADIUS** (UDP 1812/1813, comum para acesso à rede e VPN) e **TACACS+** (TCP 49, separa autenticação, autorização e contabilização, comum para administração de dispositivos). O **LDAP** (389, LDAPS 636) consulta diretórios como o Active Directory. O **Kerberos** emite tickets para single sign-on em domínios Windows. O **SAML** e o **OpenID Connect** federam identidades para aplicações em nuvem.

### Autenticação multifator

O MFA combina fatores de categorias diferentes: algo que você **sabe** (senha), algo que você **tem** (celular, token, cartão inteligente), algo que você **é** (impressão digital). Duas senhas não são MFA. O MFA bloqueia a maioria dos ataques que usam senhas roubadas.

### Criptografia

- **Em trânsito**: TLS (HTTPS, LDAPS, SMTPS), VPNs IPsec, SSH, WPA3 no Wi-Fi.
- **Em repouso**: criptografia de disco e de banco de dados, backups criptografados.
- A criptografia **simétrica** (AES) usa uma chave compartilhada e é rápida; a **assimétrica** (RSA, ECC) usa um par de chaves pública e privada, usado para troca de chaves e assinaturas.
- **PKI (infraestrutura de chave pública)**: autoridades certificadoras emitem **certificados** que vinculam uma chave pública a um nome. Navegadores e dispositivos confiam em certificados assinados por CAs confiáveis. Os certificados expiram e podem ser revogados.

### Princípios de projeto

- **Menor privilégio**: dê a usuários e sistemas somente o acesso de que precisam.
- **Defesa em profundidade**: camadas de controles (firewall, segmentação, proteção de endpoints, MFA, monitoramento), para que uma falha não exponha tudo.
- **Segmentação**: divida a rede em zonas (VLANs, sub-redes, firewalls) com regras entre elas; assim, um PC comprometido não alcança tudo.
- **Zero trust**: nunca confie apenas na localização na rede; verifique usuário, dispositivo e contexto em cada requisição de acesso (NIST SP 800-207).
- **Segregação de funções** e **necessidade de saber** para trabalhos sensíveis.

### Controles físicos e outros

Fechaduras e crachás, câmeras e descarte seguro protegem o hardware. **Tecnologias de engano**, como os **honeypots**, atraem atacantes e alertam os defensores.

### Conformidade

Leis e padrões definem os requisitos de segurança de rede: o **PCI DSS** para dados de cartão, a **LGPD**, o **GDPR** e leis semelhantes de privacidade para dados pessoais, e regras setoriais para saúde ou finanças. Eles costumam exigir segmentação, criptografia, registro de logs, revisões de acesso e localização dos dados.

### Métodos de autenticação comparados

| Método | Como funciona | Uso típico |
|---|---|---|
| Senha | Segredo compartilhado | Em todo lugar; a mais fraca sozinha |
| Código de uso único (TOTP, SMS) | Código de um aplicativo ou de uma mensagem | Segundo fator; códigos de aplicativo são mais fortes que SMS |
| Notificação push | Aprovação em um celular cadastrado | Segundo fator; use correspondência numérica contra ataques de fadiga |
| Chave de hardware ou cartão inteligente | Chave privada em um dispositivo (FIDO2, PIV) | O fator comum mais forte, resistente a phishing |
| Certificado | Certificado de dispositivo ou usuário verificado pelo servidor | 802.1X EAP-TLS, VPNs |
| Biometria | Impressão digital ou rosto, normalmente liberando uma chave guardada no dispositivo | Notebooks e celulares |

O **single sign-on (SSO)** permite que os usuários façam login uma vez e acessem muitas aplicações por meio de um provedor de identidade, o que também oferece um único lugar para aplicar o MFA e remover acessos quando alguém sai da empresa.

### Vocabulário de risco

Uma **vulnerabilidade** é uma fraqueza; uma **ameaça** é algo que poderia explorá-la; um **exploit** é o método; o **risco** combina probabilidade e impacto. Os controles de segurança reduzem o risco; raramente o eliminam, e por isso o monitoramento e a resposta continuam necessários.

## Garantir menor privilégio e não repúdio nas equipes

O plano do consultor para o escritório:

| Área | Mudança |
|---|---|
| Segmentação | VLANs para os PCs da equipe, servidores, impressoras, visitantes e gerenciamento; regras de firewall entre elas; visitantes somente com acesso à Internet |
| Autenticação | Contas individuais, MFA para e-mail, VPN e acesso remoto; WPA3-Enterprise para o Wi-Fi da equipe com RADIUS |
| Autorização | Pastas de clientes por grupo de equipe; administradores têm contas administrativas separadas, usadas somente para trabalho administrativo |
| Contabilização | Registro centralizado de acessos a arquivos, logins e eventos do firewall, guardado por 12 meses |
| Criptografia | HTTPS em todo lugar, BitLocker nos notebooks, backups criptografados, VPN para a equipe remota |
| Disponibilidade | Dois links de Internet, UPS, backups noturnos com uma cópia fora do local |

Exemplo de conjunto de regras de firewall entre zonas (simplificado):

```
Allow  STAFF   -> SERVERS   TCP 445, 443      (compartilhamentos de arquivos, aplicações web)
Allow  STAFF   -> PRINTERS  TCP 9100, 631
Allow  MGMT    -> ALL       TCP 22, 443       (somente administradores)
Allow  GUEST   -> INTERNET  any
Deny   GUEST   -> any internal
Deny   any     -> any       (registrar)
```

As respostas da auditoria ficam concretas: a segmentação e os grupos de acesso protegem a confidencialidade, o registro de logs e o controle de mudanças protegem a integridade, e a redundância e os backups protegem a disponibilidade.

Elimine contas locais compartilhadas e use logins nominais via TACACS+ ou RADIUS com MFA.

Para a auditoria, faça uma pequena revisão de acesso antes de mudar todo o escritório. Identifique primeiro o recurso, depois liste qual função precisa dele e por quê. A equipe precisa dos compartilhamentos de clientes e das aplicações web aprovadas. As impressoras precisam receber tráfego de impressão da equipe e de gerenciamento, mas não precisam se conectar ao servidor de arquivos. Dispositivos de visitantes precisam de DNS e acesso à Internet, mas não devem ter rota para as sub-redes internas. Administradores de rede precisam acessar a rede de gerenciamento por uma estação administrativa controlada, com contas nominais e MFA. Um registro de bloqueio de uma tentativa de visitante para servidor é uma evidência útil; uma conexão bem-sucedida mostraria que o limite ainda está errado. Registre o dispositivo de teste, as zonas de origem e destino, o resultado da regra, o horário e o chamado de mudança. Esse plano valida o acesso com contas de teste aprovadas, sem sondar sistemas desconhecidos nem alterar dados de produção.

Quando um prestador deixa a empresa, o provedor de identidade deve desativar a conta nominal, revogar sessões ativas quando houver suporte e remover a participação em grupos. A equipe de rede também deve revisar as contas locais dos switches e o acesso VPN, pois eles podem não acompanhar automaticamente a identidade na nuvem. Teste o resultado com uma conta aprovada que agora deve ser bloqueada e confirme que a negação aparece no log centralizado. Manter a aprovação, o resultado do teste e o evento de log juntos torna a revisão repetível e ajuda a diferenciar uma solicitação bloqueada de uma rota ausente ou de uma falha de login.

:::predict Qual conceito verifica cada requisição independentemente de vir da LAN ou WAN?
Zero trust elimina confiança implícita pela localização e valida identidade, dispositivo e autorização.
:::

:::warning Evitar manter credenciais padrão de fábrica em switches, APs ou câmeras
- **Redes planas.** Um PC infectado alcança todos os servidores. Segmente e filtre.
- **Contas administrativas compartilhadas.** Sem responsabilização, e as senhas se espalham. Use contas administrativas individuais e separadas.
- **Chamar duas senhas de MFA.** Ambas são "algo que você sabe". Adicione um segundo tipo de fator.
- **Certificados expirados.** Os serviços quebram e os usuários aprendem a clicar em avisos. Acompanhe as datas de expiração.
- **Criptografia somente em trânsito.** Um notebook roubado expõe tudo. Criptografe também em repouso.
- **Tratar o zero trust como um produto.** É uma abordagem: verificações de identidade, de saúde do dispositivo e de contexto em cada acesso.
:::

:::exam-lens Conectar princípios de segurança a arquiteturas reais de rede
- Aplicar a tríade CIA e o AAA a cenários, e conhecer RADIUS, TACACS+, LDAP, Kerberos e SAML.
- Identificar os tipos de fator de MFA.
- Explicar a criptografia em trânsito e em repouso, simétrica versus assimétrica, PKI e certificados.
- Aplicar menor privilégio, defesa em profundidade, segmentação e zero trust.
- Reconhecer os motivadores de conformidade, como PCI DSS e GDPR.

Pontos principais:

- Confidencialidade, integridade e disponibilidade são os objetivos; os controles AAA autorizam e registram o acesso.
- O MFA usa tipos diferentes de fator e impede a maioria dos ataques com senhas roubadas.
- Criptografe em trânsito e em repouso; a PKI torna as chaves públicas confiáveis.
- Menor privilégio, defesa em profundidade, segmentação e zero trust moldam projetos seguros.
- As regras de conformidade muitas vezes transformam esses princípios em requisitos.
:::
