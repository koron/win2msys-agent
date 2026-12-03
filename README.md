# koron/win2msys-agent

[![PkgGoDev](https://pkg.go.dev/badge/github.com/koron/win2msys-agent)](https://pkg.go.dev/github.com/koron/win2msys-agent)
[![Actions/Go](https://github.com/koron/win2msys-agent/actions/workflows/go.yml/badge.svg)](https://github.com/koron/win2msys-agent/actions/workflows/go.yml)
[![Ask DeepWiki](https://deepwiki.com/badge.svg)](https://deepwiki.com/koron/win2msys-agent)

Windows 付属の OpenSSH の ssh-agent を MSYS2 の ssh から利用するリレーエージェント

実行すると、名前付きパイプ `\\.\pipe\openssh-ssh-agent` を
MSYS2 の UNIX ドメインソケット `%USERPROFILE%\.ssh\agent\win2msys-agent.sock` としてブリッジする。

環境変数 `SSH_AUTH_SOCK` にこの `win2msys-agent.sock` のパスを設定すれば、
MSYS2 の ssh が利用できるようになる。

設定例:

```cmd
SET SSH_AUTH_SOCK="%USERPROFILE%\.ssh\agent\win2msys-agent.sock"
```

```bash
export SSH_AUTH_SOCK="$USERPROFILE\\.ssh\\agent\\win2msys-agent.sock"
```

注意点として、環境変数 `SSH_AUTH_SOCK` を上記のように設定しておくと、
Windows に付属の ssh は正しく機能しなくなる。
`~/.bash_local` などで設定することで、 MSYS2 環境においてのみ機能するようにしておくと良い。
