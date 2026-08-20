use image::GenericImageView;
use std::path::{Path, PathBuf};
use std::sync::Mutex;
use tauri::menu::{Menu, MenuItem};
use tauri::tray::{MouseButton, MouseButtonState, TrayIconBuilder, TrayIconEvent};
use tauri::Manager;
use winreg::enums::*;
use winreg::RegKey;
use std::fs;

mod adblock;

struct TrayHandle(#[allow(dead_code)] tauri::tray::TrayIcon<tauri::Wry>);

struct MaxState {
    maximized: bool,
    pos: Option<(i32, i32)>,
    size: Option<(u32, u32)>,
}

const MAIL_URL: &str = "https://mail.moreno.land";
const IPC_FILE: &str = "mailto_ipc.txt";

const INJECT: &str = r#"(function(){
  function inj(){
    if(document.getElementById('mm-style'))return;
    var s=document.createElement('style');s.id='mm-style';
    s.textContent='div.header,div#layout-menu,#topnav{-webkit-app-region:drag;app-region:drag}div.header button,div.header a,div.header input,div.header select,div.header textarea,div#layout-menu button,div#layout-menu a,div#layout-menu input,div#layout-menu select,div#layout-menu textarea,#topnav button,#topnav a,#topnav input,#topnav select,#topnav textarea{-webkit-app-region:no-drag;app-region:no-drag}div.header,div#layout-menu,#topnav{-webkit-user-select:none;user-select:none}#mm-close{position:fixed;top:8px;right:8px;z-index:2147483647;width:28px;height:28px;background:none;border:none;color:#fff;font:16px system-ui;cursor:pointer;display:none;line-height:28px;text-align:center}#mm-close:hover{background:rgba(220,50,50,.8)}:-webkit-full-screen{width:100vw!important;height:100vh!important}';
     document.head.appendChild(s);
     var closeBtn=document.createElement('button');closeBtn.id='mm-close';closeBtn.textContent='\u00d7';document.body.appendChild(closeBtn);
     closeBtn.addEventListener('click',function(){if(window.__TAURI__&&window.__TAURI__.core)window.__TAURI__.core.invoke('quit_app');});
     function checkLogin(){
       if(document.body.classList.contains('task-login')){
         closeBtn.style.display='block';
         if(window.__TAURI__&&window.__TAURI__.core)window.__TAURI__.core.invoke('set_login_size');
       }else{
         closeBtn.style.display='none';
         if(window.__TAURI__&&window.__TAURI__.core)window.__TAURI__.core.invoke('set_normal_size');
       }
     }
     checkLogin();setTimeout(checkLogin,1000);
     var mo=new MutationObserver(checkLogin);mo.observe(document.body,{attributes:true,attributeFilter:['class']});
   }
   inj();setTimeout(inj,500);setTimeout(inj,1500);setTimeout(inj,3000);
   document.addEventListener('dblclick',function(e){
     if(e.target.closest('button,a,input,select,textarea'))return;
      if(e.target.closest('div.header,div#layout-menu,#topnav')){
       if(window.__TAURI__&&window.__TAURI__.core)window.__TAURI__.core.invoke('toggle_maximize');
       e.preventDefault();e.stopImmediatePropagation();
     }
    },true);
    document.addEventListener('click',function(e){
      var a=e.target.closest('a[href]');
      if(!a)return;
      var href=a.getAttribute('href');if(!href)return;
      try{var u=new URL(href,location.href);if(u.host!==location.host){e.preventDefault();e.stopImmediatePropagation();if(window.__TAURI__&&window.__TAURI__.core)window.__TAURI__.core.invoke('open_external',{url:u.href});}}catch(ex){}
    },true);
    setInterval(function(){if(window.__TAURI__&&window.__TAURI__.core)window.__TAURI__.core.invoke('check_ipc');},1000);
  })();"#;

fn load_icon() -> tauri::image::Image<'static> {
    let bytes = include_bytes!("../icons/icon.png");
    if let Ok(img) = image::load_from_memory(bytes) {
        let (w, h) = img.dimensions();
        let rgba = img.into_rgba8().into_raw();
        return tauri::image::Image::new_owned(rgba, w, h);
    }
    let img = image::RgbaImage::from_pixel(64, 64, image::Rgba([55, 190, 255, 255]));
    tauri::image::Image::new_owned(img.into_raw(), 64, 64)
}

fn fetch_favicon(url: &str) -> Option<tauri::image::Image<'static>> {
    let parsed = url::Url::parse(url).ok()?;
    let scheme = parsed.scheme();
    let host = parsed.host_str()?;
    let favicon_url = format!("{}://{}/favicon.ico", scheme, host);
    let response = minreq::get(&favicon_url).with_timeout(5).send().ok()?;
    if response.status_code != 200 { return None; }
    let bytes = response.as_bytes();
    let img = image::load_from_memory(bytes).ok()?;
    let (w, h) = img.dimensions();
    let rgba = img.into_rgba8().into_raw();
    Some(tauri::image::Image::new_owned(rgba, w, h))
}

fn load_app_icon(custom_url: Option<&str>) -> tauri::image::Image<'static> {
    if let Some(url) = custom_url {
        if let Some(icon) = fetch_favicon(url) {
            return icon;
        }
    }
    load_icon()
}

#[tauri::command]
fn set_title(window: tauri::WebviewWindow, title: String) {
    window.set_title(&title).ok();
}

#[tauri::command]
fn drag_window(window: tauri::WebviewWindow) {
    window.start_dragging().ok();
}

#[tauri::command]
fn open_external(url: String) {
    let _ = std::process::Command::new("cmd").args(["/c","start",&url]).spawn();
}

#[tauri::command]
fn check_ipc(window: tauri::WebviewWindow, app: tauri::AppHandle) {
    if let Some(mailto) = read_ipc() {
        let email = mailto.replace("mailto:", "").split('&').next().unwrap_or("").to_string();
        let escaped = email.replace('\\', "\\\\").replace('\'', "\\'");
        let op_content = std::fs::read_to_string(
            Path::new(std::env::current_exe().unwrap().parent().unwrap()).join("op.txt")
        ).unwrap_or_default();
        let url_str = op_content.lines().next().map(|s| s.trim()).filter(|s| !s.is_empty()).unwrap_or(MAIL_URL).to_string();
        let compose_url = format!("{}/?_task=mail&_action=compose", url_str);
        let _ = window.eval(&format!("window.location.href='{}';", compose_url));
        let js = COMPOSE_INJECT_JS.replace("tryCompose(email)", &format!("tryCompose('{}')", escaped));
        let _ = window.eval(&js);
        window.show().ok();
        window.set_focus().ok();
    }
}

fn register_mailto(exe_path: &str) {
    let hkcu = RegKey::predef(HKEY_CURRENT_USER);
    if let Ok((key, _)) = hkcu.create_subkey(r"SOFTWARE\Classes\MorenoMail.Mailto") {
        let _ = key.set_value("", &"URL:MailTo Protocol");
        let _ = key.set_value("URL Protocol", &"");
        let _ = key.set_value("FriendlyTypeName", &"Moreno Mail");
    }
    if let Ok((key, _)) = hkcu.create_subkey(r"SOFTWARE\Classes\MorenoMail.Mailto\DefaultIcon") {
        let _ = key.set_value("", &format!("{},0", exe_path));
    }
    if let Ok((key, _)) = hkcu.create_subkey(r"SOFTWARE\Classes\MorenoMail.Mailto\shell\open\command") {
        let cmd = format!("\"{}\" \"%1\"", exe_path);
        let _ = key.set_value("", &cmd);
    }
    if let Ok((key, _)) = hkcu.create_subkey(r"SOFTWARE\Classes\mailto") {
        let _ = key.set_value("", &"URL:MailTo Protocol");
        let _ = key.set_value("URL Protocol", &"");
    }
    if let Ok((key, _)) = hkcu.create_subkey(r"SOFTWARE\Classes\mailto\DefaultIcon") {
        let _ = key.set_value("", &format!("{},0", exe_path));
    }
    if let Ok((key, _)) = hkcu.create_subkey(r"SOFTWARE\Classes\mailto\shell\open\command") {
        let cmd = format!("\"{}\" \"%1\"", exe_path);
        let _ = key.set_value("", &cmd);
    }
    if let Ok((key, _)) = hkcu.create_subkey(r"SOFTWARE\RegisteredApplications") {
        let _ = key.set_value("Moreno Mail", &"SOFTWARE\\Moreno Mail\\Capabilities");
    }
    if let Ok((key, _)) = hkcu.create_subkey(r"SOFTWARE\Moreno Mail\Capabilities") {
        let _ = key.set_value("ApplicationName", &"Moreno Mail");
        let _ = key.set_value("ApplicationDescription", &"Moreno Mail Desktop Client");
    }
    if let Ok((key, _)) = hkcu.create_subkey(r"SOFTWARE\Moreno Mail\Capabilities\UrlAssociations") {
        let _ = key.set_value("mailto", &"MorenoMail.Mailto");
    }
    if let Ok(parent) = hkcu.open_subkey(r"SOFTWARE\Microsoft\Windows\Shell\Associations\UrlAssociations\mailto") {
        let _ = parent.delete_subkey("UserChoice");
    }
}

#[tauri::command]
fn toggle_maximize(window: tauri::WebviewWindow, state: tauri::State<'_, Mutex<MaxState>>) -> Result<(), String> {
    let mut s = state.lock().map_err(|_| "state poisoned")?;
    if s.maximized {
        if let (Some((x, y)), Some((w, h))) = (s.pos, s.size) {
            window.set_size(tauri::Size::Physical(tauri::PhysicalSize::new(w, h))).map_err(|e| e.to_string())?;
            window.set_position(tauri::Position::Physical(tauri::PhysicalPosition::new(x, y))).map_err(|e| e.to_string())?;
        }
        s.maximized = false;
    } else {
        let pos = window.outer_position().map_err(|e| e.to_string())?;
        let size = window.outer_size().map_err(|e| e.to_string())?;
        s.pos = Some((pos.x, pos.y));
        s.size = Some((size.width, size.height));
        let monitor = window.current_monitor().map_err(|e| e.to_string())?.ok_or("no monitor")?;
        let wa = monitor.work_area();
        window.set_position(tauri::Position::Physical(tauri::PhysicalPosition::new(wa.position.x, wa.position.y))).map_err(|e| e.to_string())?;
        window.set_size(tauri::Size::Physical(tauri::PhysicalSize::new(wa.size.width, wa.size.height))).map_err(|e| e.to_string())?;
        s.maximized = true;
    }
    Ok(())
}

#[tauri::command]
fn set_login_size(window: tauri::WebviewWindow, state: tauri::State<'_, Mutex<MaxState>>) -> Result<(), String> {
    let s = state.lock().map_err(|_| "state poisoned")?;
    if s.maximized { return Ok(()); }
    window.set_size(tauri::Size::Logical(tauri::LogicalSize::new(480.0, 520.0))).map_err(|e| e.to_string())?;
    window.center().map_err(|e| e.to_string())?;
    Ok(())
}

#[tauri::command]
fn quit_app(app: tauri::AppHandle) {
    app.exit(0);
}

#[tauri::command]
fn set_normal_size(window: tauri::WebviewWindow, state: tauri::State<'_, Mutex<MaxState>>) -> Result<(), String> {
    let s = state.lock().map_err(|_| "state poisoned")?;
    if s.maximized { return Ok(()); }
    window.set_size(tauri::Size::Logical(tauri::LogicalSize::new(1280.0, 720.0))).map_err(|e| e.to_string())?;
    window.center().map_err(|e| e.to_string())?;
    Ok(())
}

fn is_single_instance() -> bool {
    use windows_sys::Win32::System::Threading::{CreateMutexW, ReleaseMutex};
    use std::sync::atomic::{AtomicUsize, Ordering};
    static HANDLE: AtomicUsize = AtomicUsize::new(0);
    let name: Vec<u16> = "MorenoMail_SingleInstance\0".encode_utf16().collect();
    unsafe {
        let h = CreateMutexW(std::ptr::null(), 0, name.as_ptr());
        if windows_sys::Win32::Foundation::GetLastError() == 183 { return false; }
        HANDLE.store(h as usize, Ordering::SeqCst);
        true
    }
}

fn get_ipc_dir() -> PathBuf {
    let dir = std::env::var("LOCALAPPDATA").unwrap_or_else(|_| std::env::var("TEMP").unwrap_or_else(|_| ".".into()));
    PathBuf::from(dir).join("MorenoMail")
}

fn write_ipc(mailto: &str) {
    let dir = get_ipc_dir();
    let _ = fs::create_dir_all(&dir);
    let _ = fs::write(dir.join(IPC_FILE), mailto);
}

fn read_ipc() -> Option<String> {
    let path = get_ipc_dir().join(IPC_FILE);
    let content = fs::read_to_string(&path).ok()?;
    let _ = fs::remove_file(&path);
    Some(content)
}

const COMPOSE_INJECT_JS: &str = r#"(function(){
  function tryCompose(email){
    function tryFill(){
      var inp=document.querySelector('ul.form-control.recipient-input input[type=text]');
      if(!inp){setTimeout(tryFill,500);return;}
      inp.focus();
      var nativeSetter=Object.getOwnPropertyDescriptor(window.HTMLInputElement.prototype,'value').set;
      nativeSetter.call(inp,email);
      inp.dispatchEvent(new Event('input',{bubbles:true}));
      inp.dispatchEvent(new KeyboardEvent('keydown',{key:'Enter',code:'Enter',keyCode:13,which:13,bubbles:true}));
      inp.dispatchEvent(new KeyboardEvent('keyup',{key:'Enter',code:'Enter',keyCode:13,which:13,bubbles:true}));
      inp.blur();
    }
    tryFill();
  }
  window.__morenoCompose=tryCompose;
})()"#;

#[cfg_attr(mobile, tauri::mobile_entry_point)]
pub fn run() {
    let mailto_arg: Option<String> = std::env::args().find(|a| a.to_lowercase().starts_with("mailto:"));
    if !is_single_instance() {
        if let Some(ref mailto) = mailto_arg {
            write_ipc(mailto);
        }
        return;
    }
    tauri::Builder::default()
        .manage(Mutex::new(MaxState { maximized: false, pos: None, size: None }))
        .setup(move |app| {
            let op_content = std::fs::read_to_string(
                Path::new(std::env::current_exe().unwrap().parent().unwrap()).join("op.txt")
            ).unwrap_or_default();
            let mut op_lines: Vec<&str> = op_content.lines().collect();
            let url_str = op_lines.get(0).map(|s| s.trim()).filter(|s| !s.is_empty()).unwrap_or(MAIL_URL).to_string();
            let custom_title = op_lines.get(1).map(|s| s.trim()).filter(|s| !s.is_empty()).map(|s| s.to_string());
            let has_custom_url = url_str != MAIL_URL;
            let title = custom_title.clone().unwrap_or_else(|| "Moreno Mail".to_string());

            let icon = load_app_icon(if has_custom_url { Some(&url_str) } else { None });

            let exe_path = std::env::current_exe().unwrap();
            let exe_str = exe_path.to_str().unwrap_or("").to_string();
            register_mailto(&exe_str);

            let mailto_ref = mailto_arg.clone();
            let initial_url = if mailto_ref.is_some() {
                format!("{}/?_task=mail&_action=compose", url_str)
            } else {
                url_str.clone()
            };

            let data_dir: PathBuf = app.path().app_data_dir().expect("no app data dir").join("webview");
            std::fs::create_dir_all(&data_dir).ok();

            let _window = tauri::WebviewWindowBuilder::new(
                app, "main",
                tauri::WebviewUrl::External(initial_url.parse().unwrap()),
            )
                .title(&title)
                .inner_size(1280.0, 720.0)
                .min_inner_size(640.0, 400.0)
                .center()
                .decorations(false)
                .maximizable(false)
                .additional_browser_args("--ignore-certificate-errors")
                .on_page_load(move |webview, payload| {
                    if payload.event() == tauri::webview::PageLoadEvent::Finished {
                        if custom_title.is_none() && has_custom_url {
                            webview.eval("if(window.__TAURI__&&window.__TAURI__.core)window.__TAURI__.core.invoke('set_title',{title:document.title});").ok();
                        }
                        let url = webview.url().map(|u| u.to_string()).unwrap_or_default();
                        let css = adblock::get_cosmetic_css(&url);
                        if !css.is_empty() {
                            let escaped = css.replace('\\', "\\\\").replace('`', "\\`").replace('$', "\\$");
                            let inject_css = format!("var s=document.createElement('style');s.textContent=`{}`;document.head.appendChild(s);", escaped);
                            webview.eval(&inject_css).ok();
                        }
                        let script = adblock::get_injected_script(&url);
                        if !script.is_empty() {
                            webview.eval(&script).ok();
                        }
                        webview.eval(INJECT).ok();
                        if let Some(ref mailto) = mailto_ref {
                            let email = mailto.replace("mailto:", "").split('&').next().unwrap_or("").to_string();
                            let escaped = email.replace('\\', "\\\\").replace('\'', "\\'");
                            let js = COMPOSE_INJECT_JS.replace("tryCompose(email)", &format!("tryCompose('{}')", escaped));
                            webview.eval(&js).ok();
                        }
                    }
                })
                .build()?;

            let window = app.get_webview_window("main").unwrap();
            window.set_icon(icon.clone()).ok();

            let show_label = format!("Show {}", title);
            let show_item = MenuItem::with_id(app, "show", &show_label, true, None::<&str>)?;
            let quit_item = MenuItem::with_id(app, "quit", "Quit", true, None::<&str>)?;
            let menu = Menu::with_items(app, &[&show_item, &quit_item])?;

            let tray = TrayIconBuilder::new()
                .icon(icon)
                .tooltip(&title)
                .menu(&menu)
                .show_menu_on_left_click(false)
                .on_menu_event(|app, event| match event.id.as_ref() {
                    "show" => {
                        if let Some(w) = app.get_webview_window("main") {
                            w.show().ok();
                            w.set_focus().ok();
                        }
                    }
                    "quit" => app.exit(0),
                    _ => {}
                })
                .on_tray_icon_event(|tray, event| {
                    if let TrayIconEvent::Click { button: MouseButton::Left, button_state: MouseButtonState::Up, .. } = event {
                        let app = tray.app_handle();
                        if let Some(w) = app.get_webview_window("main") {
                            if w.is_visible().unwrap_or(false) { w.hide().ok(); }
                            else { w.show().ok(); w.set_focus().ok(); }
                        }
                    }
                })
                .build(app)?;

            app.manage(TrayHandle(tray));

            let w = window.clone();
            window.on_window_event(move |event| {
                if let tauri::WindowEvent::CloseRequested { api, .. } = event {
                    api.prevent_close();
                    w.hide().ok();
                }
            });

            Ok(())
        })
        .invoke_handler(tauri::generate_handler![toggle_maximize, set_login_size, set_normal_size, quit_app, set_title, drag_window, open_external, check_ipc])
        .run(tauri::generate_context!())
        .expect("error while running tauri application");
}
