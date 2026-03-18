//go:build js && wasm

package main

import (
	"fmt"
	"strconv"
	"syscall/js"
	"time"

	"github.com/lucasepe/standupgen/internal/catalog"
	"github.com/lucasepe/standupgen/internal/generator"
	"github.com/lucasepe/standupgen/internal/output"
)

type app struct {
	document       js.Value
	languageSelect js.Value
	modeSelect     js.Value
	seedToggle     js.Value
	seedInput      js.Value
	generateButton js.Value
	randomButton   js.Value
	status         js.Value
	result         js.Value
	metaHint       js.Value
	callbacks      []js.Func
}

func main() {
	a := newApp()
	if err := a.init(); err != nil {
		js.Global().Get("console").Call("error", err.Error())
		a.setStatus(err.Error(), true)
	}

	select {}
}

func newApp() *app {
	doc := js.Global().Get("document")
	return &app{
		document:       doc,
		languageSelect: doc.Call("getElementById", "language"),
		modeSelect:     doc.Call("getElementById", "mode"),
		seedToggle:     doc.Call("getElementById", "seed-enabled"),
		seedInput:      doc.Call("getElementById", "seed"),
		generateButton: doc.Call("getElementById", "generate"),
		randomButton:   doc.Call("getElementById", "random-seed"),
		status:         doc.Call("getElementById", "status"),
		result:         doc.Call("getElementById", "result"),
		metaHint:       doc.Call("getElementById", "meta-hint"),
	}
}

func (a *app) init() error {
	locales, err := catalog.AvailableLanguages()
	if err != nil {
		return err
	}

	for _, locale := range locales {
		option := a.document.Call("createElement", "option")
		option.Set("value", locale.Code)
		option.Set("textContent", fmt.Sprintf("%s (%s)", locale.LanguageName, locale.Code))
		if locale.Code == catalog.DefaultLanguage {
			option.Set("selected", true)
		}
		a.languageSelect.Call("appendChild", option)
	}

	a.seedInput.Set("value", strconv.FormatInt(time.Now().UnixNano(), 10))
	a.seedInput.Set("disabled", true)

	a.on(a.languageSelect, "change", func(this js.Value, args []js.Value) any {
		if err := a.refreshModes(); err != nil {
			a.setStatus(err.Error(), true)
			return nil
		}
		a.setStatus("Catalog loaded.", false)
		return nil
	})

	a.on(a.seedToggle, "change", func(this js.Value, args []js.Value) any {
		enabled := a.seedToggle.Get("checked").Bool()
		a.seedInput.Set("disabled", !enabled)
		if !enabled {
			a.seedInput.Set("value", strconv.FormatInt(time.Now().UnixNano(), 10))
		}
		return nil
	})

	a.on(a.randomButton, "click", func(this js.Value, args []js.Value) any {
		a.seedInput.Set("value", strconv.FormatInt(time.Now().UnixNano(), 10))
		return nil
	})

	a.on(a.generateButton, "click", func(this js.Value, args []js.Value) any {
		if err := a.generate(); err != nil {
			a.setStatus(err.Error(), true)
			return nil
		}
		a.setStatus("Standup generated.", false)
		return nil
	})

	if err := a.refreshModes(); err != nil {
		return err
	}

	return a.generate()
}

func (a *app) refreshModes() error {
	lang := a.languageSelect.Get("value").String()
	cat, err := catalog.Load(lang, catalog.DefaultLanguage)
	if err != nil {
		return err
	}

	a.modeSelect.Set("innerHTML", "")
	for _, modeID := range catalog.AvailableModes() {
		if _, ok := cat.Modes[modeID]; !ok {
			continue
		}

		option := a.document.Call("createElement", "option")
		option.Set("value", modeID)
		option.Set("textContent", modeID)
		a.modeSelect.Call("appendChild", option)
	}

	a.metaHint.Set("textContent", fmt.Sprintf("%s selected. Labels: %s / %s / %s.",
		cat.Meta.LanguageName,
		cat.Meta.Labels.Yesterday,
		cat.Meta.Labels.Today,
		cat.Meta.Labels.Blockers,
	))

	return nil
}

func (a *app) generate() error {
	lang := a.languageSelect.Get("value").String()
	mode := a.modeSelect.Get("value").String()
	seed, err := a.currentSeed()
	if err != nil {
		return err
	}

	gen, err := generator.New(lang, seed)
	if err != nil {
		return err
	}

	standup, err := gen.Generate(mode)
	if err != nil {
		return err
	}

	sections := output.Sections(standup, gen.Catalog().Meta.Labels)
	a.result.Set("innerHTML", "")

	header := a.document.Call("createElement", "div")
	header.Set("className", "result-header")
	header.Set("innerHTML", fmt.Sprintf(
		"<span class=\"pill\">%s</span><span class=\"pill subtle\">mode: %s</span><span class=\"pill subtle\">seed: %d</span>",
		gen.Catalog().Meta.LanguageName,
		mode,
		seed,
	))
	a.result.Call("appendChild", header)

	for _, section := range sections {
		card := a.document.Call("createElement", "article")
		card.Set("className", "standup-card")

		kicker := a.document.Call("createElement", "div")
		kicker.Set("className", "standup-kicker")
		kicker.Set("textContent", section.Icon+" "+section.Label)

		body := a.document.Call("createElement", "p")
		body.Set("className", "standup-body")
		body.Set("textContent", section.Text)

		card.Call("appendChild", kicker)
		card.Call("appendChild", body)
		a.result.Call("appendChild", card)
	}

	return nil
}

func (a *app) currentSeed() (int64, error) {
	if !a.seedToggle.Get("checked").Bool() {
		return time.Now().UnixNano(), nil
	}

	raw := a.seedInput.Get("value").String()
	seed, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("seed must be a valid int64")
	}

	return seed, nil
}

func (a *app) setStatus(message string, isError bool) {
	a.status.Set("textContent", message)
	if isError {
		a.status.Set("className", "status error")
		return
	}
	a.status.Set("className", "status")
}

func (a *app) on(target js.Value, event string, fn func(this js.Value, args []js.Value) any) {
	callback := js.FuncOf(fn)
	a.callbacks = append(a.callbacks, callback)
	target.Call("addEventListener", event, callback)
}
