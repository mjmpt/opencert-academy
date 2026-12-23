---
id: netp-l-2.3
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-2.3]
lang: pt-br
title: "Dispositivos e tecnologias sem fio: padrões 802.11, canais, antenas e segurança"
summary: "Como selecionar e configurar o Wi-Fi: gerações 802.11, faixas de 2,4, 5 e 6 GHz, largura e planejamento de canais, antenas, access points autônomos e controlados, WPA2 e WPA3 e autenticação corporativa."
origin: ai-draft
sources:
  - url: https://www.ieee802.org/11/
    title: "IEEE 802.11 Wireless LAN Working Group"
    checked: 2026-11-24
    expect: ["802.11"]
  - url: https://www.wi-fi.org/discover-wi-fi/security
    title: "Wi-Fi security (Wi-Fi Alliance)"
    checked: 2026-11-24
    expect: ["wpa3"]
  - url: https://www.wi-fi.org/discover-wi-fi/wi-fi-certified-6
    title: "Wi-Fi CERTIFIED 6 (Wi-Fi Alliance)"
    checked: 2026-11-24
    expect: ["wi-fi 6"]
  - url: https://csrc.nist.gov/glossary/term/wpa3
    title: "WPA3 (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["wpa3"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief AP da sala de reunião sofre interferência cocanal em 2,4 GHz
Uma clínica odontológica reclama que o Wi-Fi das salas de tratamento cai todas as tardes, e que a rede de visitantes da sala de espera é "igual à nossa". Uma visita ao local mostra um roteador de consumo no escritório, configurado no canal 6 da faixa de 2,4 GHz com largura de 40 MHz, uma senha WPA2 compartilhada impressa na parede e um micro-ondas na copa da equipe, ao lado dele. O dono quer cobertura confiável para tablets em cinco salas, uma rede separada para visitantes e mais segurança. O técnico precisa escolher e configurar os equipamentos sem fio.
:::

## Comparar padrões 802.11, canais, antenas e segurança WPA3

### Gerações 802.11

| Padrão | Nome Wi-Fi | Faixas | Observações |
|---|---|---|---|
| 802.11n | Wi-Fi 4 | 2,4 e 5 GHz | MIMO, canais de 40 MHz |
| 802.11ac | Wi-Fi 5 | 5 GHz | Canais mais largos (80/160 MHz), MU-MIMO no downlink |
| 802.11ax | Wi-Fi 6 / 6E | 2,4 e 5 GHz (6E acrescenta 6 GHz) | OFDMA, target wake time, melhor em áreas densas |
| 802.11be | Wi-Fi 7 | 2,4, 5 e 6 GHz | Canais de 320 MHz em 6 GHz, operação multilink |

Os padrões 802.11a, b e g são legados. Uma rede opera na velocidade que os seus recursos comuns mais lentos permitem, e clientes muito antigos podem desacelerar um access point.

### Faixas e canais

- **2,4 GHz**: maior alcance, melhor penetração em paredes, mas lotada, com apenas três canais de 20 MHz sem sobreposição na maioria das regiões (**1, 6 e 11**). Micro-ondas, Bluetooth e babás eletrônicas causam interferência. Use largura de 20 MHz aqui.
- **5 GHz**: muito mais canais, menos interferência, alcance menor. Alguns canais são **canais DFS**, que precisam mudar se houver detecção de radar.
- **6 GHz** (Wi-Fi 6E e 7): muito espectro limpo e canais largos, menor alcance, exige WPA3.
- **Largura de canal**: canais mais largos (40, 80, 160, 320 MHz) dão mais velocidade por cliente, mas oferecem menos canais sem sobreposição e mais interferência. Em prédios movimentados, canais mais estreitos em mais APs costumam funcionar melhor.
- **Band steering** empurra clientes de dupla banda para 5 ou 6 GHz.

### Sinal, cobertura e antenas

A intensidade do sinal é medida em dBm (quanto mais perto de 0, mais forte; cerca de -67 dBm é uma meta comum para voz e vídeo). A **relação sinal-ruído** importa tanto quanto a intensidade. Antenas **omnidirecionais** cobrem tudo ao redor do AP; antenas **direcionais** (patch, Yagi, parabólicas) concentram a energia para corredores, armazéns ou links entre prédios. Um **site survey** (passivo e ativo, muitas vezes com mapas de calor) encontra zonas sem sinal, interferências e a quantidade certa de APs antes da instalação. Planeje a **capacidade** (número de clientes e o tráfego deles), e não apenas a cobertura.

### Tipos de access point

- APs **autônomos** são configurados um a um; servem para sites muito pequenos.
- APs **controlados** (leves) são gerenciados por um controlador de LAN sem fio, no local ou na nuvem, para configuração central, roaming e planejamento de canais e potência.
- APs **mesh** se conectam entre si sem fio onde não há como passar cabo, ao custo de vazão.
- A maioria dos APs corporativos recebe **PoE** do switch.

### SSIDs e segurança

- Cada **SSID** é uma rede sem fio separada, muitas vezes mapeada para a sua própria VLAN (equipe, visitantes, IoT). SSIDs demais desperdiçam tempo de ar com beacons.
- O **WPA2-Personal** (chave pré-compartilhada, AES-CCMP) é comum, mas uma senha compartilhada é difícil de trocar.
- O **WPA3-Personal** substitui o handshake PSK pelo **SAE**, que resiste à adivinhação offline da senha.
- O **WPA2 ou WPA3-Enterprise** usa **802.1X** com um servidor RADIUS, de modo que cada usuário ou dispositivo tem credenciais próprias (EAP-TLS com certificados é o método comum mais forte).
- Redes de **visitantes** usam isolamento de clientes, um portal cativo e uma VLAN separada com acesso somente à Internet.
- Evite WEP, WPA (TKIP) e WPS com PIN, que estão quebrados.

### Roaming e comportamento dos clientes

Quem decide quando fazer roaming são os clientes, e não os access points. Um notebook costuma permanecer conectado a um AP distante até o sinal ficar muito fraco, o que se chama **cliente pegajoso (sticky client)**. Três emendas ajudam: o **802.11k** dá aos clientes uma lista de APs vizinhos, o **802.11v** permite que a rede sugira um AP melhor, e o **802.11r** (fast BSS transition) encurta a reautenticação para que as chamadas de voz sobrevivam à troca de AP. Defina uma **taxa mínima de dados** sensata para que clientes distantes sejam empurrados para APs mais próximos, e mantenha as células sobrepostas em cerca de 15 a 20 por cento, para que sempre haja um próximo AP para onde migrar. Teste o roaming caminhando com uma chamada de voz ativa.

## Planejar cobertura sobreposta sem saturar o airtime

O plano do técnico para a clínica:

1. **Survey**: uma caminhada rápida com um aplicativo de survey mostra -78 dBm nas salas de tratamento 4 e 5, e forte interferência de 2,4 GHz perto da copa.
2. **Equipamentos**: três APs Wi-Fi 6 de teto, gerenciados por um controlador na nuvem, alimentados por um pequeno switch PoE.
3. **Canais**: 2,4 GHz nos canais 1, 6 e 11, com 20 MHz e potência de transmissão reduzida; 5 GHz com canais de 40 MHz, com atribuição automática de canal e potência.
4. **SSIDs e VLANs**:

| SSID | Segurança | VLAN | Acesso |
|---|---|---|---|
| Clinica-Equipe | WPA3/WPA2-Enterprise (802.1X, RADIUS) | 10 | Sistemas internos |
| Clinica-Dispositivos | WPA3-Personal, chave única | 20 | Somente tablets de imagem |
| Clinica-Visitantes | Aberto com portal cativo, isolamento de clientes | 30 | Somente Internet |

5. **Portas do switch** para os APs são trunks que transportam as VLANs 10, 20 e 30, com a VLAN de gerenciamento como nativa.

Depois da instalação, o sinal em cada sala fica entre -55 e -63 dBm, e as quedas da tarde cessam: o micro-ondas ainda afeta o 2,4 GHz, mas os tablets agora usam 5 GHz.

Prefira 5 GHz e 6 GHz com potência moderada em locais densos e adote WPA3-Enterprise (802.1X).

:::predict Quais três canais sem sobreposição devem ser usados em APs 2,4 GHz adjacentes?
Os canais 1, 6 e 11 não se sobrepõem em operação de 20 MHz em 2,4 GHz.
:::

:::warning Evitar deixar potência máxima fixa em escritórios internos densos
- **Canais de 40 MHz em 2,4 GHz.** Eles se sobrepõem quase a toda a faixa. Use 20 MHz ali.
- **Canais diferentes de 1, 6 e 11 em 2,4 GHz.** A sobreposição parcial causa mais interferência do que compartilhar um canal.
- **Potência máxima de transmissão em todo lugar.** Os clientes ficam presos a APs distantes e fazem roaming mal. Ajuste a potência com o survey.
- **Uma única senha compartilhada para a equipe.** Quem sai da empresa mantém o acesso. Use 802.1X ou chaves por dispositivo.
- **SSID de visitantes na VLAN interna.** Visitantes alcançam sistemas internos. Separe e isole.
- **Pular o site survey.** Paredes, vidros, metal e água mudam a cobertura. Meça antes e depois.
:::

:::exam-lens Selecionar bandas, larguras de canal, antenas e autenticação
- Comparar padrões 802.11, faixas e larguras de canal, e escolhê-los para um cenário.
- Planejar canais (1, 6, 11 em 2,4 GHz), potência e posicionamento de APs a partir de um site survey.
- Escolher antenas e tipos de AP: autônomo, controlado, mesh.
- Configurar SSIDs, o mapeamento de VLANs, WPA2 e WPA3 Personal e Enterprise, o isolamento de visitantes e os portais cativos.

Pontos principais:

- Wi-Fi 6, 6E e 7 acrescentam eficiência e espectro; o 6 GHz exige WPA3.
- O 2,4 GHz tem três canais limpos; 5 e 6 GHz oferecem mais capacidade em alcance menor.
- Site surveys, a escolha de antenas e o ajuste de potência determinam a cobertura real.
- APs controlados centralizam a configuração e o roaming.
- Use WPA3 ou 802.1X Enterprise, mapeie SSIDs para VLANs e isole os visitantes.
:::
