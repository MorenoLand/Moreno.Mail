package main

import (
	"embed"
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

//go:embed frontend/dist/*
var frontendAssets embed.FS

const mailURL = "https://mail.moreno.land"

const blankHTML = "<!doctype html><html><head><meta charset=\"utf-8\"><title>Moreno Mail</title></head><body style=\"margin:0;background:#000\"></body></html>"

const pageScript = `(function(){
function post(message){
try{
if(window.chrome&&window.chrome.webview&&window.chrome.webview.postMessage){window.chrome.webview.postMessage(message);return true;}
if(window.webkit&&window.webkit.messageHandlers&&window.webkit.messageHandlers.external){window.webkit.messageHandlers.external.postMessage(message);return true;}
if(window._wails&&typeof window._wails.invoke==='function'){window._wails.invoke(message);return true;}
}catch(e){}
return false;
}
function call(type,payload){post('mm:'+JSON.stringify({type:type,payload:payload||null}));}
function ready(){post('wails:runtime:ready');}
ready();
setTimeout(ready,50);
function external(href){
try{
var u=new URL(href,location.href);
if((u.protocol==='http:'||u.protocol==='https:')&&u.host!==location.host){if(window.top===window)call('open_external',{url:u.href});else window.top.postMessage({mmOpen:u.href},'*');return true;}
}catch(err){}
return false;
}
if(window.top===window)window.addEventListener('message',function(e){
var d=e.data;
if(!d||typeof d.mmOpen!=='string')return;
try{var u=new URL(d.mmOpen);if(u.protocol==='http:'||u.protocol==='https:')call('open_external',{url:u.href});}catch(err){}
});
document.addEventListener('click',function(e){
var a=e.target&&e.target.closest?e.target.closest('a[href],area[href]'):null;
if(a&&external(a.href)){e.preventDefault();e.stopPropagation();}
},true);
document.addEventListener('auxclick',function(e){
var a=e.target&&e.target.closest?e.target.closest('a[href],area[href]'):null;
if(a&&external(a.href)){e.preventDefault();e.stopPropagation();}
},true);
var nativeOpen=window.open;
window.open=function(u){return u&&external(String(u))?null:nativeOpen.apply(window,arguments);};
function start(){
if(window.top!==window||!document.body||document.documentElement.dataset.morenoMailBooted==='1')return;
document.documentElement.dataset.morenoMailBooted='1';
var style=document.createElement('style');
style.id='mm-style';
style.textContent='div.header,div#layout-menu,#topnav{--wails-draggable:drag;-webkit-app-region:drag;app-region:drag}div.header button,div.header a,div.header input,div.header select,div.header textarea,div#layout-menu button,div#layout-menu a,div#layout-menu input,div#layout-menu select,div#layout-menu textarea,#topnav button,#topnav a,#topnav input,#topnav select,#topnav textarea{--wails-draggable:no-drag;-webkit-app-region:no-drag;app-region:no-drag}body{-webkit-user-select:none;user-select:none}#mm-drag-region{position:fixed;top:0;left:0;right:44px;height:40px;z-index:2147483646;display:none;--wails-draggable:drag;-webkit-app-region:drag;app-region:drag}#mm-close{position:fixed;top:8px;right:8px;width:28px;height:28px;background:none;border:none;color:#fff;font:16px system-ui,sans-serif;line-height:28px;text-align:center;cursor:pointer;display:none}#mm-close:hover{background:rgba(220,50,50,.8)}';
(document.head||document.documentElement).appendChild(style);
var closeBtn=document.createElement('div');
closeBtn.id='mm-close';
closeBtn.textContent='×';
closeBtn.style.cssText='z-index:2147483647;-webkit-app-region:no-drag;app-region:no-drag';
closeBtn.onclick=function(e){e.preventDefault();e.stopPropagation();call('quit_app');};
document.body.appendChild(closeBtn);
var dragRegion=document.createElement('div');
dragRegion.id='mm-drag-region';
document.body.appendChild(dragRegion);
function checkLogin(){
var login=document.body.classList.contains('task-login');
closeBtn.style.display=login?'block':'none';
dragRegion.style.display=(login||!document.querySelector('div.header,div#layout-menu,#topnav'))?'block':'none';
call(login?'set_login_size':'set_normal_size');
}
checkLogin();
setTimeout(checkLogin,1000);
setTimeout(checkLogin,3000);
new MutationObserver(checkLogin).observe(document.body,{attributes:true,attributeFilter:['class']});
document.addEventListener('dblclick',function(e){
var t=e.target&&e.target.closest?e.target.closest('button,a,input,select,textarea'):null;
if(t)return;
var drag=e.target&&e.target.closest?e.target.closest('#mm-drag-region,div.header,div#layout-menu,#topnav'):null;
if(drag){e.preventDefault();e.stopPropagation();call('toggle_maximize');}
},true);
document.addEventListener('mousedown',function(e){
if(e.button!==0)return;
var t=e.target&&e.target.closest?e.target.closest('button,a,input,select,textarea'):null;
var drag=e.target&&e.target.closest?e.target.closest('#mm-drag-region,div.header,div#layout-menu,#topnav'):null;
if(!t&&drag)call('drag_window');
},true);
setInterval(function(){call('check_ipc');},1000);
call('page_ready',{url:location.href});
if(__MORENO_AUTO_TITLE__&&location.protocol!=='about:'&&location.protocol!=='data:')call('set_title',{title:document.title});
}
if(document.readyState==='loading')document.addEventListener('DOMContentLoaded',start,{once:true});else start();
})();`

const composeScript = `(function(email){
function tryCompose(){
var input=document.querySelector('ul.form-control.recipient-input input[type=text]');
if(!input)return false;
var setter=Object.getOwnPropertyDescriptor(HTMLInputElement.prototype,'value').set;
if(setter)setter.call(input,email);else input.value=email;
input.dispatchEvent(new Event('input',{bubbles:true}));
input.dispatchEvent(new KeyboardEvent('keydown',{key:'Enter',code:'Enter',keyCode:13,which:13,bubbles:true}));
input.dispatchEvent(new KeyboardEvent('keyup',{key:'Enter',code:'Enter',keyCode:13,which:13,bubbles:true}));
input.blur();
return true;
}
window.__morenoCompose=tryCompose;
tryCompose();
var timer=setInterval(function(){if(tryCompose())clearInterval(timer);},500);
})('__MORENO_EMAIL__');`

type appConfig struct {
	url           string
	title         string
	customURL     bool
	titleProvided bool
	autoTitle     bool
}

type maxState struct {
	maximized bool
	x         int
	y         int
	width     int
	height    int
}

type mailApp struct {
	app                 *application.App
	pendingComposeEmail string
	pendingComposeMutex sync.Mutex
	maxState            maxState
	maxStateMutex       sync.Mutex
}

type bridgeMessage struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

type titlePayload struct {
	Title string `json:"title"`
}

type URLPayload struct {
	URL string `json:"url"`
}

func main() {
	args := os.Args[1:]
	mailto := ""
	if len(args) > 0 && strings.HasPrefix(args[0], "mailto:") {
		mailto = args[0]
	}
	if !acquireSingleInstance() {
		if mailto != "" {
			if err := writeIPC(mailto); err != nil {
				log.Printf("write mailto IPC: %v", err)
			}
		}
		return
	}

	cfg := readAppConfig()
	if err := registerMailto(executablePath()); err != nil {
		log.Printf("register mailto: %v", err)
	}
	icon := loadAppIcon(cfg.url, cfg.customURL)
	webviewDataPath := webviewDataPath()

	runtime := &mailApp{}
	app := application.New(application.Options{
		Name:        "Moreno Mail",
		Description: "A lightweight desktop client for Moreno Mail.",
		Icon:        icon,
		Assets:      application.AssetOptions{Handler: application.BundledAssetFileServer(frontendAssets)},
		Windows: application.WindowsOptions{
			WebviewUserDataPath:   webviewDataPath,
			AdditionalBrowserArgs: []string{"--ignore-certificate-errors"},
		},
		RawMessageHandler: runtime.handleRawMessage,
	})
	runtime.app = app
	initialURL := cfg.url
	if mailto != "" {
		initialURL = composeURL(cfg.url)
	}

	window := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:                "main",
		Title:               cfg.title,
		Width:               1280,
		Height:              720,
		MinWidth:            640,
		MinHeight:           400,
		URL:                 initialURL,
		HTML:                blankHTML,
		JS:                  strings.ReplaceAll(pageScript, "__MORENO_AUTO_TITLE__", strconv.FormatBool(cfg.autoTitle)),
		Frameless:           true,
		InitialPosition:     application.WindowCentered,
		Windows:             application.WindowsWindow{DisableFramelessWindowDecorations: false, NonClientRegionSupport: true},
		MaximiseButtonState: application.ButtonHidden,
		DevToolsEnabled:     true,
	})
	window.RegisterHook(events.Common.WindowClosing, func(event *application.WindowEvent) {
		window.Hide()
		event.Cancel()
	})
	var firstNavigation sync.Once
	window.RegisterHook(events.Common.WindowRuntimeReady, func(*application.WindowEvent) {
		firstNavigation.Do(func() {
			if mailto != "" {
				runtime.setPendingComposeEmail(mailtoAddress(mailto))
			}
			window.SetURL(initialURL)
		})
	})

	tray := app.SystemTray.New()
	tray.SetIcon(icon)
	tray.SetTooltip(cfg.title)
	menu := app.NewMenu()
	menu.Add("Show " + cfg.title).OnClick(func(*application.Context) {
		window.Show().Focus()
	})
	menu.Add("Quit").OnClick(func(*application.Context) {
		app.Quit()
	})
	tray.SetMenu(menu)
	tray.OnClick(func() {
		if window.IsVisible() {
			window.Hide()
		} else {
			window.Show().Focus()
		}
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

func (m *mailApp) handleRawMessage(window application.Window, message string, _ *application.OriginInfo) {
	if !strings.HasPrefix(message, "mm:") {
		return
	}
	var command bridgeMessage
	if err := json.Unmarshal([]byte(strings.TrimPrefix(message, "mm:")), &command); err != nil {
		return
	}
	switch command.Type {
	case "set_title":
		var payload titlePayload
		if json.Unmarshal(command.Payload, &payload) == nil {
			window.SetTitle(payload.Title)
		}
	case "drag_window":
		window.HandleMessage("wails:drag")
	case "open_external":
		var payload URLPayload
		if json.Unmarshal(command.Payload, &payload) == nil {
			openExternal(payload.URL)
		}
	case "check_ipc":
		m.checkIPC(window)
	case "toggle_maximize":
		m.toggleMaximize(window)
	case "set_login_size":
		m.setLoginSize(window)
	case "set_normal_size":
		m.setNormalSize(window)
	case "quit_app":
		m.app.Quit()
	case "page_ready":
		var payload URLPayload
		if json.Unmarshal(command.Payload, &payload) == nil {
			m.pageReady(window, payload.URL)
		}
	}
}

func (m *mailApp) pageReady(window application.Window, pageURL string) {
	css := cosmeticCSS(pageURL)
	if css != "" {
		encoded, _ := json.Marshal(css)
		window.ExecJS("(function(){var s=document.getElementById('mm-adblock-style');if(!s){s=document.createElement('style');s.id='mm-adblock-style';(document.head||document.documentElement).appendChild(s);}s.textContent=" + string(encoded) + ";})();")
	}
	if script := injectedScript(pageURL); script != "" {
		window.ExecJS(script)
	}
	if email := m.takePendingComposeEmail(); email != "" {
		encoded, _ := json.Marshal(email)
		window.ExecJS(strings.ReplaceAll(composeScript, "'__MORENO_EMAIL__'", string(encoded)))
	}
}

func (m *mailApp) checkIPC(window application.Window) {
	value, err := readIPC()
	if err != nil || strings.TrimSpace(value) == "" {
		return
	}
	email := mailtoAddress(value)
	if email == "" {
		return
	}
	cfg := readAppConfig()
	m.setPendingComposeEmail(email)
	window.SetURL(composeURL(cfg.url)).Show().Focus()
}

func (m *mailApp) toggleMaximize(window application.Window) {
	m.maxStateMutex.Lock()
	defer m.maxStateMutex.Unlock()
	if m.maxState.maximized {
		window.SetPosition(m.maxState.x, m.maxState.y)
		window.SetSize(m.maxState.width, m.maxState.height)
		m.maxState.maximized = false
		return
	}
	x, y := window.Position()
	width, height := window.Size()
	screen, err := window.GetScreen()
	if err != nil || screen == nil {
		return
	}
	area := screen.PhysicalWorkArea
	if area.Width == 0 || area.Height == 0 {
		area = screen.WorkArea
	}
	m.maxState = maxState{maximized: true, x: x, y: y, width: width, height: height}
	window.SetPosition(area.X, area.Y)
	window.SetSize(area.Width, area.Height)
}

func (m *mailApp) setLoginSize(window application.Window) {
	m.maxStateMutex.Lock()
	defer m.maxStateMutex.Unlock()
	if !m.maxState.maximized {
		window.SetSize(480, 520).Center()
	}
}

func (m *mailApp) setNormalSize(window application.Window) {
	m.maxStateMutex.Lock()
	defer m.maxStateMutex.Unlock()
	if !m.maxState.maximized {
		window.SetSize(1280, 720).Center()
	}
}

func (m *mailApp) setPendingComposeEmail(email string) {
	m.pendingComposeMutex.Lock()
	m.pendingComposeEmail = email
	m.pendingComposeMutex.Unlock()
}

func (m *mailApp) takePendingComposeEmail() string {
	m.pendingComposeMutex.Lock()
	defer m.pendingComposeMutex.Unlock()
	email := m.pendingComposeEmail
	m.pendingComposeEmail = ""
	return email
}

func mailtoAddress(value string) string {
	return strings.Split(strings.TrimPrefix(strings.TrimSpace(value), "mailto:"), "&")[0]
}

func composeURL(base string) string {
	return strings.TrimRight(base, "/") + "/?_task=mail&_action=compose"
}

func readAppConfig() appConfig {
	config := appConfig{url: mailURL, title: "Moreno Mail"}
	path := filepath.Join(filepath.Dir(executablePath()), "op.txt")
	data, err := os.ReadFile(path)
	if err == nil {
		lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
		if len(lines) > 0 && strings.TrimSpace(lines[0]) != "" {
			config.url = strings.TrimSpace(lines[0])
		}
		if len(lines) > 1 && strings.TrimSpace(lines[1]) != "" {
			config.title = strings.TrimSpace(lines[1])
			config.titleProvided = true
		}
	}
	config.customURL = config.url != mailURL
	config.autoTitle = config.customURL && !config.titleProvided
	return config
}

func executablePath() string {
	path, err := os.Executable()
	if err != nil {
		return "."
	}
	return path
}

func webviewDataPath() string {
	base, err := os.UserConfigDir()
	if err != nil || base == "" {
		return ""
	}
	path := filepath.Join(base, "land.moreno.mail", "webview")
	if err := os.MkdirAll(path, 0700); err != nil {
		return ""
	}
	return path
}
