# KnobVol — Controle de volume por aplicativo no Windows

Aplicativo desktop experimental para Windows, escrito em Go, que permite selecionar uma sessão de áudio de um aplicativo e controlar seu volume individual por meio de teclas configuráveis.

> **Status:** projeto em desenvolvimento. O código-fonte está disponível para estudo e colaboração. Ainda não é uma versão estável ou oficialmente testada para distribuição ampla.

![Captura de tela do KnobVol](docs/screenshot.webp)

## Funcionalidades presentes no código atual

- Enumeração de sessões de áudio em dispositivos de saída ativos usando Windows Core Audio / COM.
- Ajuste do volume das sessões associadas ao processo selecionado.
- Seleção de um aplicativo detectado ou inclusão manual de um executável.
- Configuração de teclas de aumentar e diminuir o volume.
- Captura global de teclado por meio de um hook de baixo nível do Windows.
- Ícone na área de notificação (system tray).
- Opção para iniciar com o Windows.
- Persistência de configurações em JSON no diretório de configuração do usuário.
- Interface nativa desenhada com Win32, GDI e GDI+.

## Limitações conhecidas

- O aplicativo agrupa sessões pelo nome do executável. Se um processo tiver várias sessões, o ajuste pode afetar todas as sessões correspondentes.
- O reconhecimento de sites como YouTube é heurístico: o código procura palavras no título de janelas do navegador. Isso **não equivale a identificar e controlar com garantia uma aba individual**.
- O código percorre os dispositivos de saída ativos, mas a interface atual não oferece um seletor explícito de dispositivo.
- A integração com knobs depende de o teclado/software associado emitir eventos de teclado que possam ser capturados. O código atual não usa uma API dedicada da Logitech.
- Temas personalizáveis, seleção/importação de ícones e controle independente de abas ainda não estão implementados.

## Requisitos

- Windows 10 ou Windows 11.
- Go 1.24 ou versão compatível com a diretiva `go` declarada em `go.mod`.
- Arquitetura Windows compatível com a compilação escolhida (por exemplo, amd64).

O projeto usa APIs nativas do Windows e a biblioteca padrão do Go; não há dependências Go externas declaradas atualmente.

## Compilar no Windows

Abra o PowerShell na pasta do repositório e execute:

```powershell
gofmt -w .\main.go
go version
go build -o .\KnobVol.exe .
```

Execute `KnobVol.exe` para abrir o aplicativo.

> A compilação e os testes devem ser feitos em uma máquina Windows. Este repositório ainda precisa de uma rotina de testes automatizados e de validação em diferentes versões/dispositivos do Windows.

## Configurações e arquivos locais

As preferências são gravadas em `config.json` dentro do diretório de configuração do usuário, em uma pasta chamada `VolumePorApp`. O aplicativo também grava um `debug.log` nesse diretório, contendo informações de diagnóstico e nomes de processos/sessões de áudio detectados.

Esses arquivos locais não fazem parte do repositório e não devem ser enviados ao GitHub.

## Segurança e privacidade

O aplicativo instala um hook global de teclado de baixo nível para reconhecer as teclas configuradas. Quando uma tecla corresponde a uma ação configurada, o evento é consumido para evitar que o volume geral do sistema seja alterado.

O código não deve ser tratado como auditado ou certificado. Antes de distribuir executáveis, revise o tratamento de erros das chamadas Win32/COM, o ciclo de vida dos recursos nativos e o comportamento do hook de teclado. O `debug.log` registra nomes de processos/sessões detectados; considere isso ao compartilhar logs.

## Estrutura atual

```text
.
├── main.go
├── go.mod
└── docs/
    └── screenshot.webp
```

## Roadmap

- [ ] Separar interface, áudio, teclado e configurações em módulos.
- [ ] Adicionar testes e validação de erros das APIs Win32/COM.
- [ ] Implementar seleção explícita do dispositivo de saída.
- [ ] Melhorar identificação de sessões e aplicativos.
- [ ] Avaliar integração de navegador para controle real por aba.
- [ ] Adicionar personalização de temas.
- [ ] Adicionar obtenção e personalização de ícones.
- [ ] Documentar e testar a integração com teclados/knobs Logitech.

## Contribuições

Sugestões, relatos de bugs e pull requests são bem-vindos. Ao reportar problemas, informe a versão do Windows, a versão do Go e os passos para reproduzir o comportamento. Não anexe arquivos `config.json` ou logs sem revisar seu conteúdo.

## Licença

Nenhuma licença foi incluída nesta versão inicial. Sem uma licença, outras pessoas não recebem automaticamente permissão para reutilizar, modificar ou redistribuir o código. Escolha uma licença antes de convidar contribuições ou permitir reutilização do projeto.
