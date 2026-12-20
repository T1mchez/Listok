package main

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

func dataDir() (string, error) {
	dir, err := os.UserConfigDir()
	return filepath.Join(dir, "Listok"), err
}

type id = objc.ID

var sel = objc.RegisterName

func send(obj id, name string, args ...any) id { return obj.Send(sel(name), args...) }
func class(name string) id                     { return id(objc.GetClass(name)) }
func newObj(name string) id                    { return send(class(name), "new") }
func str(s string) id                          { return send(class("NSString"), "stringWithUTF8String:", s) }

func loadFramework(name string) error {
	_, err := purego.Dlopen("/System/Library/Frameworks/"+name+".framework/"+name, purego.RTLD_NOW|purego.RTLD_GLOBAL)
	return err
}
func showError(message string) {
	if loadFramework("AppKit") != nil {
		return
	}
	send(class("NSApplication"), "sharedApplication")
	alert(str(message), false)
}
func alert(message id, confirm bool) bool {
	a := newObj("NSAlert")
	defer send(a, "release")
	send(a, "setMessageText:", str("Листок"))
	send(a, "setInformativeText:", message)
	send(a, "addButtonWithTitle:", str("OK"))
	if confirm {
		send(a, "addButtonWithTitle:", str("Отмена"))
	}
	return send(a, "runModal") == 1000
}

// WebKit provides native completion blocks, whose first argument is the block itself.
type nativeBlock struct {
	isa             uintptr
	flags, reserved uint32
	invoke          uintptr
}

func makeDelegate() (id, error) {
	c, err := objc.RegisterClass("ListokDelegate", objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{
		{Cmd: sel("applicationShouldTerminateAfterLastWindowClosed:"), Fn: func(_ id, _ objc.SEL, _ id) bool { return true }},
		{Cmd: sel("webView:runJavaScriptConfirmPanelWithMessage:initiatedByFrame:completionHandler:"), Fn: func(_ id, _ objc.SEL, _ id, msg id, _ id, block *nativeBlock) {
			var finish func(*nativeBlock, bool)
			purego.RegisterFunc(&finish, block.invoke)
			finish(block, alert(msg, true))
		}},
		{Cmd: sel("webView:runJavaScriptAlertPanelWithMessage:initiatedByFrame:completionHandler:"), Fn: func(_ id, _ objc.SEL, _ id, msg id, _ id, block *nativeBlock) {
			var finish func(*nativeBlock)
			purego.RegisterFunc(&finish, block.invoke)
			alert(msg, false)
			finish(block)
		}},
	})
	if err != nil {
		return 0, err
	}
	return send(id(c), "new"), nil
}

func installMenu(app id) {
	bar := newObj("NSMenu")
	add := func(title string) id {
		root := newObj("NSMenuItem")
		send(bar, "addItem:", root)
		sub := send(send(class("NSMenu"), "alloc"), "initWithTitle:", str(title))
		send(root, "setSubmenu:", sub)
		return sub
	}
	item := func(menu id, name, action, key string) {
		send(menu, "addItemWithTitle:action:keyEquivalent:", str(name), sel(action), str(key))
	}
	mainMenu := add("Листок")
	item(mainMenu, "Закрыть окно", "performClose:", "w")
	item(mainMenu, "Завершить Листок", "terminate:", "q")
	edit := add("Правка")
	item(edit, "Отменить", "undo:", "z")
	item(edit, "Вырезать", "cut:", "x")
	item(edit, "Скопировать", "copy:", "c")
	item(edit, "Вставить", "paste:", "v")
	item(edit, "Выделить всё", "selectAll:", "a")
	send(app, "setMainMenu:", bar)
}

func window(url, _ string) error {
	for _, framework := range []string{"AppKit", "WebKit"} {
		if err := loadFramework(framework); err != nil {
			return err
		}
	}
	pool := newObj("NSAutoreleasePool")
	defer send(pool, "drain")
	app := send(class("NSApplication"), "sharedApplication")
	send(app, "setActivationPolicy:", 0)
	delegate, err := makeDelegate()
	if err != nil {
		return err
	}
	send(app, "setDelegate:", delegate)
	installMenu(app)
	type rect struct{ X, Y, W, H float64 }
	frame := rect{0, 0, 1080, 760}
	win := send(send(class("NSWindow"), "alloc"), "initWithContentRect:styleMask:backing:defer:", frame, 15, 2, false)
	web := send(send(class("WKWebView"), "alloc"), "initWithFrame:configuration:", frame, newObj("WKWebViewConfiguration"))
	if win == 0 || web == 0 {
		return errors.New("Не удалось создать окно WebKit")
	}
	send(web, "setUIDelegate:", delegate)
	send(win, "setContentView:", web)
	send(win, "setTitle:", str("Листок"))
	send(win, "center")
	send(win, "makeKeyAndOrderFront:", id(0))
	send(app, "activateIgnoringOtherApps:", true)
	u := send(class("NSURL"), "URLWithString:", str(url))
	req := send(class("NSURLRequest"), "requestWithURL:", u)
	send(web, "loadRequest:", req)
	send(app, "run")
	return nil
}
