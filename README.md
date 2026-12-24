# kakiko - A SKK Frontend Processor for Text Terminals

kakiko is a frontend processor for text terminals which enables Japanese text input by using SKK method.

* [Introduction in Japanese](docs/intro.md)

## Build

kakiko is written in Go.
You need Go build tools and [Task](https://taskfile.dev/).
Run `task` and executable file `kakiko` will be built.

## Run

When you run `kakiko` without any argument, the default shell for the user will be invoked which is wrapped by kakiko SKK FEP.

When you run `kakiko` with command argument, the command will be invoked instead of the default shell.

## Dictionary

A minimal dictionary is embedded on kakiko executable file.
If you want to use larger dictionary, run `kakiko -download` which downloads [nonkakiko-dict-modern-large.cdb](https://tea.kareha.org/cup/nonkakiko/raw/branch/main/dict/nonkakiko-dict-modern-large.cdb) and place it `$HOME/.config/kakiko/nonkakiko-dict-downloaded.cdb`.
`kakiko -download-legacy` option is also available which downloads legacy large dictionary.

## Options

* `-d` specifies config directory.
* `-extended` uses extended dictionaries.
* `-unlock` force deletes lock.
* `-download` downloads and places larger dictionary.

## Line editing mode

When you type `Ctrl-L` kakiko enters line editing mode.
In line editing mode, typed characters are buffered and not send directly.

By typing `Ctrl-L` again and kakiko exits line editing mode.

When you type `Ctrl-L` twice, a `Ctrl-L` will be sent to guest application.

## Synchronize user dictionary

When you use several kakiko processes, there may be conflicts on user dictionary states.
In such cases, you can type `Ctrl-L` then `Ctrl-G` to synchronize user dictionary.
