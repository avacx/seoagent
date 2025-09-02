#![cfg_attr(
    all(not(debug_assertions), target_os = "windows"),
    windows_subsystem = "windows"
)]

use std::process::{Command, Stdio};
use tauri::{Manager, State};

#[derive(Default)]
struct AppState {
    go_process: std::sync::Mutex<Option<std::process::Child>>,
}

#[tauri::command]
async fn start_backend(state: State<'_, AppState>) -> Result<String, String> {
    let mut process_guard = state.go_process.lock().unwrap();
    
    if process_guard.is_some() {
        return Ok("Backend already running".to_string());
    }
    
    // 启动 Go 后端服务
    match Command::new("../xiaohongshu-publisher")
        .stdout(Stdio::piped())
        .stderr(Stdio::piped())
        .spawn() {
        Ok(child) => {
            *process_guard = Some(child);
            Ok("Backend started successfully".to_string())
        }
        Err(e) => Err(format!("Failed to start backend: {}", e))
    }
}

#[tauri::command]
async fn stop_backend(state: State<'_, AppState>) -> Result<String, String> {
    let mut process_guard = state.go_process.lock().unwrap();
    
    if let Some(mut process) = process_guard.take() {
        match process.kill() {
            Ok(_) => Ok("Backend stopped successfully".to_string()),
            Err(e) => Err(format!("Failed to stop backend: {}", e))
        }
    } else {
        Ok("Backend not running".to_string())
    }
}

fn main() {
    tauri::Builder::default()
        .manage(AppState::default())
        .invoke_handler(tauri::generate_handler![start_backend, stop_backend])
        .setup(|app| {
            // 应用启动时自动启动后端
            let app_handle = app.handle();
            tauri::async_runtime::spawn(async move {
                tokio::time::sleep(tokio::time::Duration::from_secs(1)).await;
                let _ = app_handle.emit_all("backend-starting", {});
            });
            Ok(())
        })
        .run(tauri::generate_context!())
        .expect("error while running tauri application");
}