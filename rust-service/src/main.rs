//! Минимальный HTTP-сервис на std: /ping, /health, /info.
//! `rust-service healthcheck` — проба для HEALTHCHECK (в образе нет curl).
use std::env;
use std::io::{Read, Write};
use std::net::{TcpListener, TcpStream};
use std::process::ExitCode;
use std::thread;
use std::time::Duration;

fn port() -> u16 {
    env::var("PORT").ok().and_then(|p| p.parse().ok()).unwrap_or(8093)
}

fn route(path: &str) -> (u16, String) {
    match path {
        "/ping" => (200, r#"{"message":"pong"}"#.to_string()),
        "/health" => (200, r#"{"status":"ok"}"#.to_string()),
        "/info" => (
            200,
            format!(
                r#"{{"service":"rust","greeting":"{}"}}"#,
                env::var("GREETING").unwrap_or_else(|_| "hello".into())
            ),
        ),
        _ => (404, r#"{"error":"not found"}"#.to_string()),
    }
}

fn handle(mut stream: TcpStream) {
    let mut buf = [0u8; 2048];
    let n = match stream.read(&mut buf) {
        Ok(n) => n,
        Err(_) => return,
    };
    let req = String::from_utf8_lossy(&buf[..n]);
    let path = req.split_whitespace().nth(1).unwrap_or("/");
    let (code, body) = route(path);
    let status = if code == 200 { "OK" } else { "Not Found" };
    let resp = format!(
        "HTTP/1.1 {code} {status}\r\nContent-Type: application/json\r\nContent-Length: {}\r\nConnection: close\r\n\r\n{body}",
        body.len()
    );
    let _ = stream.write_all(resp.as_bytes());
}

fn healthcheck() -> ExitCode {
    let addr = format!("127.0.0.1:{}", port());
    let Ok(mut s) = TcpStream::connect(&addr) else { return ExitCode::FAILURE };
    let _ = s.set_read_timeout(Some(Duration::from_secs(2)));
    if s.write_all(b"GET /health HTTP/1.1\r\nHost: x\r\n\r\n").is_err() {
        return ExitCode::FAILURE;
    }
    let mut out = String::new();
    let _ = s.read_to_string(&mut out);
    if out.starts_with("HTTP/1.1 200") { ExitCode::SUCCESS } else { ExitCode::FAILURE }
}

fn main() -> ExitCode {
    if env::args().nth(1).as_deref() == Some("healthcheck") {
        return healthcheck();
    }
    let listener = TcpListener::bind(("0.0.0.0", port())).expect("bind");
    eprintln!("rust-service слушает :{}", port());
    for stream in listener.incoming().flatten() {
        thread::spawn(|| handle(stream));
    }
    ExitCode::SUCCESS
}

#[cfg(test)]
mod tests {
    use super::route;

    #[test]
    fn routes() {
        assert_eq!(route("/ping").0, 200);
        assert_eq!(route("/health").0, 200);
        assert_eq!(route("/nope").0, 404);
    }
}
