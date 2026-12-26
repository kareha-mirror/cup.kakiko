package skk

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"tea.kareha.org/cup/termi/rbuf"

	"tea.kareha.org/cup/kakiko/internal/fep"
	"tea.kareha.org/cup/kakiko/internal/kana"
	"tea.kareha.org/cup/kakiko/internal/skk/dict"
)

const DownloadedDictName = "nonkakiko-dict-downloaded.cdb"

type inputMode int

const (
	inputASCII inputMode = iota
	inputHira
	inputKata
	inputZen
)

type Engine struct {
	dicts dict.Dicts
	save  bool

	inputMode inputMode
	inputBuf  rbuf.RuneBuf
	inputPrev string
	conv      *conv

	stack   []*conv
	regMode bool
	regBuf  rbuf.RuneBuf

	lineMode bool
	lineBuf  rbuf.RuneBuf
	linePass bool

	deleteMode bool

	pasteMode bool

	message string

	out strings.Builder
}

func NewEngine(dicts []string) (*Engine, error) {
	d := dict.Dicts{}
	for _, di := range dicts {
		if di == "" {
			continue
		}
		sd, err := dict.StaticFromString(di)
		if err != nil {
			return nil, err
		}
		d.AddDict(sd)
	}

	return &Engine{
		dicts: d,
		save:  true,

		inputMode: inputASCII,
		inputBuf:  rbuf.RuneBuf{},
		inputPrev: "",
		conv:      newConv(),

		stack:   []*conv{},
		regMode: false,
		regBuf:  rbuf.RuneBuf{},

		lineMode: false,
		lineBuf:  rbuf.RuneBuf{},
		linePass: false,

		deleteMode: false,

		pasteMode: false,

		message: "",

		out: strings.Builder{},
	}, nil
}

func (en *Engine) AddDict(d dict.Dict) {
	en.dicts.AddDict(d)
}

func (en *Engine) SetUserDict(d dict.UserDict) {
	en.dicts.SetUserDict(d)
}

func (en *Engine) SetDiffDict(d dict.UserDict) {
	en.dicts.SetDiffDict(d)
}

func getSKKDictPath(dir string) string {
	return filepath.Join(dir, DownloadedDictName)
}

func getSKKUserDictPath(dir string) string {
	return filepath.Join(dir, "kakiko-dict-user.txt")
}

func getSKKDiffDictPath(dir string) string {
	return filepath.Join(dir, "kakiko-dict-diff.txt")
}

func (en *Engine) Init(dir string) error {
	dictPath := getSKKDictPath(dir)
	_, err := os.Stat(dictPath)
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	} else {
		mainDict := dict.CDBFromPath(dictPath)
		en.AddDict(mainDict)
	}

	userDictPath := getSKKUserDictPath(dir)
	userDict := dict.DynamicFromPath(userDictPath)
	en.SetUserDict(userDict)

	diffDictPath := getSKKDiffDictPath(dir)
	diffDict := dict.DynamicFromPath(diffDictPath)
	en.SetDiffDict(diffDict)

	return nil
}

func (en *Engine) Finish() error {
	return en.dicts.Finish(en.save)
}

func (en *Engine) Sync() error {
	return en.dicts.Sync()
}

func (en *Engine) resetInputBuf() {
	en.inputBuf.Reset()
	en.inputPrev = ""
}

func (en *Engine) removeHeadInputBuf() {
	en.inputBuf.RemoveHead()
	en.inputPrev = ""
}

func (en *Engine) output(update bool) (string, fep.Cmd) {
	s := en.out.String()
	en.out.Reset()
	if update {
		return s, fep.CmdDraw
	} else {
		return s, fep.CmdNone
	}
}

func (en *Engine) pushConv() {
	en.stack = append(en.stack, en.conv)
	en.conv = newConv()
}

func (en *Engine) popConv() bool {
	n := len(en.stack)
	if n < 1 {
		return false
	}
	en.conv = en.stack[n-1]
	en.stack = en.stack[:n-1]
	return n > 1
}

func (en *Engine) beginReg() {
	en.regMode = true
	en.conv.out.WriteString(en.regBuf.String())
	en.regBuf.Reset()
	en.pushConv()
}

func (en *Engine) endReg() {
	en.resetInputBuf()
	if !en.popConv() {
		en.regMode = false
	}
}

func (en *Engine) writeRune(r rune) {
	if en.regMode {
		en.regBuf.WriteRune(r)
	} else if en.lineMode {
		en.lineBuf.WriteRune(r)
	} else {
		en.out.WriteRune(r)
	}
}

func (en *Engine) writeString(s string) {
	if en.regMode {
		en.regBuf.WriteString(s)
	} else if en.lineMode {
		en.lineBuf.WriteString(s)
	} else {
		en.out.WriteString(s)
	}
}

func (en *Engine) flushPartial() {
	s := strings.Builder{}
	s.WriteString(en.conv.out.String())

	s.WriteString(en.conv.okuri.String())
	s.WriteString(en.conv.tail.String())
	en.writeString(s.String())
}

func (en *Engine) hiraStem() string {
	return kana.KataToHira(en.conv.stem.String())
}

func (en *Engine) flush() {
	s := strings.Builder{}
	s.WriteString(en.conv.out.String())

	if en.conv.hasCands() {
		if en.conv.stem.RuneCount() > 0 {
			s.WriteString(en.conv.cand())
			en.dicts.Add(en.hiraStem(), en.conv.cand())
		}
	} else {
		s.WriteString(en.conv.stemBody())
	}

	s.WriteString(en.conv.okuri.String())
	s.WriteString(en.conv.tail.String())
	en.writeString(s.String())
}

func (en *Engine) resetConv() {
	if en.regMode {
		en.conv.resetPartial()
	} else {
		en.conv.reset()
	}
}
