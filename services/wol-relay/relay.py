#!/usr/bin/env python3
"""
VeroDesk WoL Relay — micro-agente Wake-on-LAN per NAS/Linux in LAN (network_mode: host).
Apre esclusivamente una connessione WebSocket outbound TLS verso desk.verotek.io
senza esporre porte o tunnel pubblici, risponde a ping/pong e invia Magic Packet UDP
sulla rete locale quando riceve un comando `wol_send` dal signaling VeroDesk.
"""

from __future__ import annotations

import base64
import hashlib
import ipaddress
import json
import os
import select
import signal
import socket
import ssl
import struct
import sys
import time
from typing import Iterable

WS_GUID = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"
RUNNING = True


def log(msg: str) -> None:
    ts = time.strftime("%Y-%m-%d %H:%M:%S")
    print(f"{ts} [wol-relay] {msg}", flush=True)


def normalize_mac(raw: str) -> str:
    hex_chars = "".join(ch for ch in str(raw or "") if ch in "0123456789abcdefABCDEF").upper()
    if len(hex_chars) != 12:
        return ""
    return ":".join(hex_chars[i : i + 2] for i in range(0, 12, 2))


def build_magic_packet(mac: str) -> bytes:
    norm = normalize_mac(mac)
    if not norm:
        raise ValueError(f"MAC address non valido: {mac!r}")
    mac_bytes = bytes.fromhex(norm.replace(":", ""))
    return b"\xff" * 6 + mac_bytes * 16


def valid_ipv4(addr: str) -> str:
    s = str(addr or "").strip()
    if not s:
        return ""
    try:
        ip = ipaddress.IPv4Address(s)
        if ip.is_loopback or ip.is_unspecified:
            return ""
        return str(ip)
    except ValueError:
        return ""


def send_magic_packet(
    mac: str,
    broadcasts: Iterable[str],
    extra_broadcast: str = "",
    bind_ip: str = "",
    bursts: int = 3,
    burst_delay: float = 0.15,
) -> tuple[int, list[str]]:
    pkt = build_magic_packet(mac)
    targets: list[str] = []
    for raw in list(broadcasts) + [extra_broadcast]:
        ip = valid_ipv4(raw)
        if ip and ip not in targets:
            targets.append(ip)
    if not targets:
        targets = ["255.255.255.255"]

    sent = 0
    used_targets: list[str] = []
    clean_bind = valid_ipv4(bind_ip)

    for burst_idx in range(max(1, bursts)):
        for target in targets:
            for port in (9, 7):
                sock = socket.socket(socket.AF_INET, socket.SOCK_DGRAM, socket.IPPROTO_UDP)
                try:
                    sock.setsockopt(socket.SOL_SOCKET, socket.SO_BROADCAST, 1)
                    if clean_bind:
                        try:
                            sock.bind((clean_bind, 0))
                        except OSError:
                            pass
                    sock.sendto(pkt, (target, port))
                    sent += 1
                    label = f"{target}:{port}"
                    if label not in used_targets:
                        used_targets.append(label)
                except OSError as exc:
                    log(f"Avviso invio UDP verso {target}:{port} fallito: {exc}")
                finally:
                    sock.close()
        if burst_idx + 1 < bursts and burst_delay > 0:
            time.sleep(burst_delay)

    return sent, used_targets


class SimpleWSClient:
    """Client WebSocket RFC 6455 minimale su TLS (stdlib puro)."""

    def __init__(self, host: str, port: int, path: str, timeout: float = 15.0) -> None:
        self.host = host
        self.port = port
        self.path = path
        self.timeout = timeout
        self.sock: ssl.SSLSocket | None = None
        self._buf = bytearray()

    def connect(self) -> None:
        raw = socket.create_connection((self.host, self.port), timeout=self.timeout)
        raw.setsockopt(socket.IPPROTO_TCP, socket.TCP_NODELAY, 1)
        raw.setsockopt(socket.SOL_SOCKET, socket.SO_KEEPALIVE, 1)

        ctx = ssl.create_default_context()
        tls = ctx.wrap_socket(raw, server_hostname=self.host)
        tls.settimeout(self.timeout)
        self.sock = tls

        key = base64.b64encode(os.urandom(16)).decode("ascii")
        expected_accept = base64.b64encode(
            hashlib.sha1((key + WS_GUID).encode("ascii")).digest()
        ).decode("ascii")

        host_header = self.host if self.port == 443 else f"{self.host}:{self.port}"
        req = (
            f"GET {self.path} HTTP/1.1\r\n"
            f"Host: {host_header}\r\n"
            f"Upgrade: websocket\r\n"
            f"Connection: Upgrade\r\n"
            f"Sec-WebSocket-Key: {key}\r\n"
            f"Sec-WebSocket-Version: 13\r\n"
            f"User-Agent: VeroDesk-WoL-Relay/1.0\r\n"
            f"\r\n"
        )
        tls.sendall(req.encode("ascii"))

        header_buf = bytearray()
        while b"\r\n\r\n" not in header_buf:
            chunk = tls.recv(4096)
            if not chunk:
                raise ConnectionError("Connessione chiusa durante handshake WebSocket")
            header_buf.extend(chunk)
            if len(header_buf) > 16384:
                raise ConnectionError("Header risposta handshake troppo grande")

        sep = header_buf.index(b"\r\n\r\n")
        head_bytes = bytes(header_buf[:sep])
        self._buf = bytearray(header_buf[sep + 4 :])

        lines = head_bytes.decode("iso-8859-1").split("\r\n")
        if not lines or " 101 " not in lines[0]:
            raise ConnectionError(f"Handshake rifiutato: {lines[0] if lines else 'vuoto'}")

        headers: dict[str, str] = {}
        for line in lines[1:]:
            if ":" in line:
                k, v = line.split(":", 1)
                headers[k.strip().lower()] = v.strip()

        if headers.get("sec-websocket-accept") != expected_accept:
            raise ConnectionError("Sec-WebSocket-Accept non valido")

        tls.settimeout(10.0)

    def close(self, send_close_frame: bool = True) -> None:
        if self.sock is None:
            return
        try:
            if send_close_frame:
                self.send_frame(0x8, b"")
        except OSError:
            pass
        try:
            self.sock.close()
        except OSError:
            pass
        self.sock = None
        self._buf.clear()

    def has_data(self, wait_sec: float = 1.0) -> bool:
        if self._buf:
            return True
        if self.sock is None:
            return False
        if self.sock.pending() > 0:
            return True
        readable, _, _ = select.select([self.sock], [], [], wait_sec)
        return bool(readable)

    def _read_exact(self, n: int) -> bytes:
        assert self.sock is not None
        while len(self._buf) < n:
            chunk = self.sock.recv(max(4096, n - len(self._buf)))
            if not chunk:
                raise ConnectionError("EOF dal server WebSocket")
            self._buf.extend(chunk)
        out = bytes(self._buf[:n])
        del self._buf[:n]
        return out

    def send_frame(self, opcode: int, payload: bytes) -> None:
        assert self.sock is not None
        mask = os.urandom(4)
        length = len(payload)
        header = bytearray([0x80 | (opcode & 0x0F)])
        if length < 126:
            header.append(0x80 | length)
        elif length < 65536:
            header.append(0x80 | 126)
            header.extend(struct.pack("!H", length))
        else:
            header.append(0x80 | 127)
            header.extend(struct.pack("!Q", length))
        header.extend(mask)
        masked = bytes(b ^ mask[i % 4] for i, b in enumerate(payload))
        self.sock.sendall(bytes(header) + masked)

    def send_json(self, obj: dict) -> None:
        data = json.dumps(obj, separators=(",", ":")).encode("utf-8")
        self.send_frame(0x1, data)

    def read_message(self) -> tuple[int, bytes]:
        """Legge un messaggio WebSocket completo (gestendo eventuale frammentazione)."""
        msg_opcode: int | None = None
        fragments = bytearray()
        while True:
            b1, b2 = self._read_exact(2)
            fin = bool(b1 & 0x80)
            opcode = b1 & 0x0F
            masked = bool(b2 & 0x80)
            length = b2 & 0x7F
            if length == 126:
                length = struct.unpack("!H", self._read_exact(2))[0]
            elif length == 127:
                length = struct.unpack("!Q", self._read_exact(8))[0]
            if length > 1024 * 1024:
                raise ConnectionError(f"Frame troppo grande ({length} byte)")
            mask_key = self._read_exact(4) if masked else b""
            payload = self._read_exact(length) if length > 0 else b""
            if masked:
                payload = bytes(b ^ mask_key[i % 4] for i, b in enumerate(payload))

            # Frame di controllo possono arrivare in mezzo a frammenti
            if opcode >= 0x8:
                return opcode, payload

            if opcode != 0x0:
                msg_opcode = opcode
            fragments.extend(payload)
            if fin:
                return (msg_opcode if msg_opcode is not None else 0x1), bytes(fragments)


def handle_signal(signum: int, _frame: object) -> None:
    global RUNNING
    log(f"Ricevuto segnale {signum}: chiusura in corso...")
    RUNNING = False


def run_forever() -> int:
    code = "".join(ch for ch in os.environ.get("VERODESK_CODE", "") if ch.isdigit())
    if len(code) != 9:
        log("ERRORE: VERODESK_CODE deve contenere esattamente 9 cifre.")
        return 2

    ws_host = os.environ.get("VERODESK_WS_HOST", "desk.verotek.io").strip() or "desk.verotek.io"
    ws_port = int(os.environ.get("VERODESK_WS_PORT", "443"))
    broadcasts = [
        x.strip()
        for x in os.environ.get("WOL_BROADCASTS", "192.168.1.255,255.255.255.255").split(",")
        if x.strip()
    ]
    bind_ip = os.environ.get("WOL_BIND_IP", "").strip()
    ping_interval = max(10.0, float(os.environ.get("PING_INTERVAL_SEC", "25")))
    pong_timeout = max(ping_interval * 2.2, float(os.environ.get("PONG_TIMEOUT_SEC", "70")))

    signal.signal(signal.SIGTERM, handle_signal)
    signal.signal(signal.SIGINT, handle_signal)

    path = f"/ws?code={code}&role=host"
    pretty_code = f"{code[:3]}-{code[3:6]}-{code[6:]}"
    log(
        f"Avvio VeroDesk WoL Relay v1.0 (codice={pretty_code}, host={ws_host}, "
        f"broadcasts={broadcasts}, bind_ip={bind_ip or 'auto'})"
    )

    backoff = 2.0
    while RUNNING:
        client = SimpleWSClient(ws_host, ws_port, path)
        try:
            client.connect()
            log(f"Connesso al signaling wss://{ws_host}{path}")
            backoff = 2.0
            last_ping = 0.0
            last_rx = time.monotonic()

            # Ping iniziale immediato per registrare l'heartbeat sul Durable Object
            client.send_json({"type": "ping"})
            last_ping = time.monotonic()

            while RUNNING:
                now = time.monotonic()
                if now - last_ping >= ping_interval:
                    client.send_json({"type": "ping"})
                    last_ping = now

                if now - last_rx > pong_timeout:
                    raise TimeoutError(f"Nessuna risposta pong da {int(now - last_rx)}s")

                if not client.has_data(wait_sec=1.0):
                    continue

                opcode, payload = client.read_message()
                last_rx = time.monotonic()

                if opcode == 0x8:
                    close_code = struct.unpack("!H", payload[:2])[0] if len(payload) >= 2 else 0
                    reason = payload[2:].decode("utf-8", errors="replace") if len(payload) > 2 else ""
                    log(f"Server ha chiuso il WebSocket (code={close_code}, reason={reason!r})")
                    break
                if opcode == 0x9:
                    client.send_frame(0xA, payload)
                    continue
                if opcode == 0xA:
                    continue
                if opcode != 0x1:
                    continue

                try:
                    msg = json.loads(payload.decode("utf-8"))
                except (UnicodeDecodeError, json.JSONDecodeError):
                    continue

                mtype = str(msg.get("type") or "")
                if mtype == "pong":
                    continue
                if mtype == "wol_send":
                    mac = normalize_mac(msg.get("mac", ""))
                    extra_bcast = str(msg.get("broadcast") or "")
                    if not mac:
                        log(f"Comando wol_send ignorato: MAC non valido ({msg.get('mac')!r})")
                        continue
                    sent, targets = send_magic_packet(
                        mac,
                        broadcasts=broadcasts,
                        extra_broadcast=extra_bcast,
                        bind_ip=bind_ip,
                    )
                    log(
                        f"Magic Packet LAN inviato per {mac}: {sent} pacchetti UDP su {', '.join(targets)}"
                    )
                elif mtype in ("auth", "offer", "access_request", "hello"):
                    client.send_json(
                        {
                            "type": "auth_fail",
                            "reason": "Questo nodo è un Relay Wake-on-LAN dedicato (nessun desktop remoto).",
                        }
                    )
                    log(f"Richiesta sessione ({mtype}) rifiutata: nodo solo Relay WoL.")
        except Exception as exc:
            if RUNNING:
                log(f"Connessione interrotta ({exc}). Riconnessione tra {int(backoff)}s...")
        finally:
            client.close(send_close_frame=not RUNNING)

        if RUNNING:
            slept = 0.0
            while RUNNING and slept < backoff:
                time.sleep(0.5)
                slept += 0.5
            backoff = min(30.0, backoff * 2.0)

    log("Arrestato pulitamente.")
    return 0


if __name__ == "__main__":
    sys.exit(run_forever())

