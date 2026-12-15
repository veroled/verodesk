import Darwin
import Foundation

/// Invio nativo di Wake-on-LAN Magic Packet UDP broadcast direttamente da iPhone/iPad sulla rete Wi-Fi locale.
/// Funziona senza NAS e senza altri PC accesi quando il dispositivo iOS è sulla stessa LAN del PC target.
enum LocalWoL {
    static func normalizeMAC(_ raw: String) -> String? {
        let hex = raw.uppercased().filter { ("0"..."9").contains($0) || ("A"..."F").contains($0) }
        guard hex.count == 12 else { return nil }
        var pairs: [String] = []
        pairs.reserveCapacity(6)
        var idx = hex.startIndex
        for _ in 0..<6 {
            let next = hex.index(idx, offsetBy: 2)
            pairs.append(String(hex[idx..<next]))
            idx = next
        }
        return pairs.joined(separator: ":")
    }

    static func buildMagicPacket(mac: String) -> [UInt8]? {
        guard let norm = normalizeMAC(mac) else { return nil }
        let parts = norm.split(separator: ":")
        guard parts.count == 6 else { return nil }
        var macBytes: [UInt8] = []
        macBytes.reserveCapacity(6)
        for p in parts {
            guard let b = UInt8(p, radix: 16) else { return nil }
            macBytes.append(b)
        }
        var pkt = [UInt8](repeating: 0xFF, count: 6)
        pkt.reserveCapacity(102)
        for _ in 0..<16 {
            pkt.append(contentsOf: macBytes)
        }
        return pkt
    }

    @discardableResult
    static func sendMagicPacket(mac: String) -> Bool {
        guard let packet = buildMagicPacket(mac: mac) else { return false }
        let fd = Darwin.socket(AF_INET, SOCK_DGRAM, IPPROTO_UDP)
        guard fd >= 0 else { return false }
        defer { Darwin.close(fd) }

        var broadcastEnable: Int32 = 1
        _ = Darwin.setsockopt(
            fd,
            SOL_SOCKET,
            SO_BROADCAST,
            &broadcastEnable,
            socklen_t(MemoryLayout<Int32>.size)
        )

        var sentAny = false
        for port: UInt16 in [9, 7] {
            var addr = sockaddr_in()
            addr.sin_len = UInt8(MemoryLayout<sockaddr_in>.size)
            addr.sin_family = sa_family_t(AF_INET)
            addr.sin_port = port.bigEndian
            addr.sin_addr.s_addr = INADDR_BROADCAST

            let result = packet.withUnsafeBytes { rawBuf in
                withUnsafePointer(to: &addr) { addrPtr in
                    addrPtr.withMemoryRebound(to: sockaddr.self, capacity: 1) { saPtr in
                        Darwin.sendto(
                            fd,
                            rawBuf.baseAddress,
                            rawBuf.count,
                            0,
                            saPtr,
                            socklen_t(MemoryLayout<sockaddr_in>.size)
                        )
                    }
                }
            }
            if result == packet.count {
                sentAny = true
            }
        }
        return sentAny
    }
}
