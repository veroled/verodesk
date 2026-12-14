import CoreMedia
import CoreVideo
import Foundation
import ReplayKit
import UIKit
@preconcurrency import WebRTC

final class SampleHandler: RPBroadcastSampleHandler, @unchecked Sendable {
    private let workQueue = DispatchQueue(label: "io.verotek.desk.broadcast.queue")
    private var factory: RTCPeerConnectionFactory?
    private var peerConnection: RTCPeerConnection?
    private var videoSource: RTCVideoSource?
    private var videoCapturer: RTCVideoCapturer?
    private var videoTrack: RTCVideoTrack?
    private var webSocket: URLSessionWebSocketTask?
    private var urlSession: URLSession?
    private var assistCode = ""
    private var assistPin = ""
    private var signalingBaseURL = "wss://desk.verotek.io/ws"
    private var isAuthorized = false
    private var lastFrameWidth: Int = 720
    private var lastFrameHeight: Int = 1280
    private var isStopped = false

    override func broadcastStarted(withSetupInfo setupInfo: [String: NSObject]?) {
        let creds = AssistSharedConfig.loadCredentials()
        guard creds.code.count == 9, creds.pin.count == 6 else {
            AssistSharedConfig.setState(.error, detail: "Apri VeroDesk e genera un codice prima di condividere.")
            let err = NSError(
                domain: "io.verotek.desk.broadcast",
                code: 1,
                userInfo: [NSLocalizedDescriptionKey: "Apri prima VeroDesk nella scheda Ricevi assistenza per generare ID e PIN."]
            )
            finishBroadcastWithError(err)
            return
        }

        assistCode = creds.code
        assistPin = creds.pin
        signalingBaseURL = creds.signalingURL
        isStopped = false
        isAuthorized = false

        workQueue.async { [weak self] in
            self?.setupWebRTC()
            self?.connectSignaling()
        }
    }

    override func broadcastPaused() {
        AssistSharedConfig.setState(.waiting)
    }

    override func broadcastResumed() {
        AssistSharedConfig.setState(isAuthorized ? .live : .waiting)
    }

    override func broadcastFinished() {
        workQueue.sync {
            cleanup(sendBye: true)
        }
    }

    override func processSampleBuffer(_ sampleBuffer: CMSampleBuffer, with sampleBufferType: RPSampleBufferType) {
        guard sampleBufferType == .video, !isStopped else { return }
        guard let pixelBuffer = CMSampleBufferGetImageBuffer(sampleBuffer) else { return }

        let w = CVPixelBufferGetWidth(pixelBuffer)
        let h = CVPixelBufferGetHeight(pixelBuffer)
        if w > 0, h > 0 {
            lastFrameWidth = w
            lastFrameHeight = h
        }

        guard let source = videoSource, let capturer = videoCapturer else { return }

        let rtcBuffer = RTCCVPixelBuffer(pixelBuffer: pixelBuffer)
        let tsNs = Int64(CMTimeGetSeconds(CMSampleBufferGetPresentationTimeStamp(sampleBuffer)) * 1_000_000_000)

        var rotation: RTCVideoRotation = ._0
        if let rawOrient = CMGetAttachment(sampleBuffer, key: RPVideoSampleOrientationKey as CFString, attachmentModeOut: nil) as? NSNumber,
           let orient = CGImagePropertyOrientation(rawValue: rawOrient.uint32Value) {
            switch orient {
            case .left, .leftMirrored: rotation = ._90
            case .down, .downMirrored: rotation = ._180
            case .right, .rightMirrored: rotation = ._270
            default: rotation = ._0
            }
        }

        let frame = RTCVideoFrame(buffer: rtcBuffer, rotation: rotation, timeStampNs: tsNs)
        source.capturer(capturer, didCapture: frame)
    }

    private func setupWebRTC() {
        RTCInitializeSSL()
        let encoderFactory = RTCDefaultVideoEncoderFactory()
        let decoderFactory = RTCDefaultVideoDecoderFactory()
        let fac = RTCPeerConnectionFactory(encoderFactory: encoderFactory, decoderFactory: decoderFactory)
        let source = fac.videoSource()
        // Cap a 720p/30fps per stare largamente sotto il limite RAM 50 MB delle Broadcast Extension iOS
        source.adaptOutputFormat(toWidth: 720, height: 1280, fps: 30)
        let capturer = RTCVideoCapturer(delegate: source)
        let track = fac.videoTrack(with: source, trackId: "verodesk-ios-screen")
        track.isEnabled = true

        self.factory = fac
        self.videoSource = source
        self.videoCapturer = capturer
        self.videoTrack = track
    }

    private func connectSignaling() {
        guard var comps = URLComponents(string: signalingBaseURL) else { return }
        comps.queryItems = [
            URLQueryItem(name: "code", value: assistCode),
            URLQueryItem(name: "role", value: "host"),
        ]
        guard let url = comps.url else { return }

        let cfg = URLSessionConfiguration.default
        cfg.waitsForConnectivity = false
        let session = URLSession(configuration: cfg)
        let ws = session.webSocketTask(with: url)
        self.urlSession = session
        self.webSocket = ws
        AssistSharedConfig.setState(.waiting)
        ws.resume()
        receiveLoop()
    }

    private func receiveLoop() {
        webSocket?.receive { [weak self] result in
            guard let self, !self.isStopped else { return }
            switch result {
            case .failure:
                self.workQueue.async {
                    AssistSharedConfig.setState(.error, detail: "Connessione signaling interrotta")
                }
            case .success(let message):
                let text: String?
                switch message {
                case .string(let s): text = s
                case .data(let d): text = String(data: d, encoding: .utf8)
                @unknown default: text = nil
                }
                if let text {
                    self.workQueue.async {
                        self.handleSignalingMessage(text)
                    }
                }
                self.receiveLoop()
            }
        }
    }

    private func sendRawString(_ str: String) {
        webSocket?.send(.string(str)) { _ in }
    }

    private func sendJSON(_ dict: [String: Any]) {
        guard let data = try? JSONSerialization.data(withJSONObject: dict),
              let str = String(data: data, encoding: .utf8)
        else { return }
        sendRawString(str)
    }

    private func handleSignalingMessage(_ text: String) {
        guard let data = text.data(using: .utf8),
              let json = try? JSONSerialization.jsonObject(with: data) as? [String: Any],
              let type = json["type"] as? String
        else { return }

        switch type {
        case "auth":
            let provided = (json["pin"] as? String ?? "").replacingOccurrences(of: " ", with: "")
            if provided != assistPin {
                sendJSON(["type": "auth_fail", "reason": "PIN non corretto."])
                return
            }
            isAuthorized = true
            AssistSharedConfig.setState(.live)
            sendJSON([
                "type": "auth_ok",
                "hostName": "iPhone / iPad",
                "width": lastFrameWidth,
                "height": lastFrameHeight,
                "encoder": "Apple VideoToolbox (ReplayKit)",
                "fps": 30,
                "mode": "view_only",
                "allowSave": false,
                "persistent": false,
                "singleSession": true,
                "expiresAt": 0,
            ])

        case "offer":
            guard isAuthorized, let sdp = json["sdp"] as? String else { return }
            fetchIceServersAndAnswer(remoteSDP: sdp)

        case "ice":
            guard let candObj = json["candidate"] as? [String: Any],
                  let sdp = candObj["candidate"] as? String
            else { return }
            let sdpMid = candObj["sdpMid"] as? String
            let sdpMLineIndex = (candObj["sdpMLineIndex"] as? NSNumber)?.int32Value ?? 0
            let ice = RTCIceCandidate(sdp: sdp, sdpMLineIndex: sdpMLineIndex, sdpMid: sdpMid)
            peerConnection?.add(ice) { _ in }

        case "peer_left", "bye":
            isAuthorized = false
            peerConnection?.close()
            peerConnection = nil
            AssistSharedConfig.setState(.waiting)

        default:
            break
        }
    }

    private func fetchIceServersAndAnswer(remoteSDP: String) {
        let fallbackServers: [RTCIceServer] = [
            RTCIceServer(urlStrings: ["stun:stun.cloudflare.com:3478", "stun:stun.l.google.com:19302"])
        ]
        let url = URL(string: "https://desk.verotek.io/api/ice-servers")!
        let req = URLRequest(url: url, timeoutInterval: 2.5)
        URLSession.shared.dataTask(with: req) { [weak self] data, resp, _ in
            var parsed: [RTCIceServer] = []
            if let http = resp as? HTTPURLResponse, http.statusCode == 200,
               let data,
               let obj = try? JSONSerialization.jsonObject(with: data) as? [String: Any],
               let arr = obj["iceServers"] as? [[String: Any]] {
                for item in arr {
                    let urls: [String]
                    if let list = item["urls"] as? [String] {
                        urls = list
                    } else if let single = item["urls"] as? String {
                        urls = [single]
                    } else {
                        continue
                    }
                    let username = item["username"] as? String
                    let credential = item["credential"] as? String
                    parsed.append(RTCIceServer(urlStrings: urls, username: username, credential: credential))
                }
            }
            let chosen = parsed.isEmpty ? fallbackServers : parsed
            self?.workQueue.async { [weak self] in
                self?.createPeerConnectionAndAnswer(remoteSDP: remoteSDP, iceServers: chosen)
            }
        }.resume()
    }

    private func createPeerConnectionAndAnswer(remoteSDP: String, iceServers: [RTCIceServer]) {
        guard !isStopped, let factory else { return }
        peerConnection?.close()

        let rtcConfig = RTCConfiguration()
        rtcConfig.iceServers = iceServers
        rtcConfig.sdpSemantics = .unifiedPlan
        rtcConfig.continualGatheringPolicy = .gatherContinually

        let constraints = RTCMediaConstraints(mandatoryConstraints: nil, optionalConstraints: nil)
        guard let pc = factory.peerConnection(with: rtcConfig, constraints: constraints, delegate: self) else { return }
        self.peerConnection = pc

        if let videoTrack {
            pc.add(videoTrack, streamIds: ["verodesk-ios-stream"])
        }

        let remoteDesc = RTCSessionDescription(type: .offer, sdp: remoteSDP)
        pc.setRemoteDescription(remoteDesc) { [weak self] err in
            guard let self, err == nil else { return }
            let ansConstraints = RTCMediaConstraints(mandatoryConstraints: nil, optionalConstraints: nil)
            pc.answer(for: ansConstraints) { [weak self] sdp, ansErr in
                guard let self, let sdp, ansErr == nil else { return }
                pc.setLocalDescription(sdp) { [weak self] setErr in
                    guard let self, setErr == nil else { return }
                    self.workQueue.async {
                        self.sendJSON(["type": "answer", "sdp": sdp.sdp])
                    }
                }
            }
        }
    }

    private func cleanup(sendBye: Bool) {
        isStopped = true
        isAuthorized = false
        if sendBye {
            sendJSON(["type": "bye", "reason": "Trasmissione iOS terminata dall'utente."])
        }
        peerConnection?.close()
        peerConnection = nil
        webSocket?.cancel(with: .normalClosure, reason: nil)
        webSocket = nil
        urlSession?.invalidateAndCancel()
        urlSession = nil
        videoTrack = nil
        videoCapturer = nil
        videoSource = nil
        factory = nil
        AssistSharedConfig.setState(.idle)
    }
}

extension SampleHandler: RTCPeerConnectionDelegate {
    func peerConnection(_ peerConnection: RTCPeerConnection, didChange stateChanged: RTCSignalingState) {}
    func peerConnection(_ peerConnection: RTCPeerConnection, didAdd stream: RTCMediaStream) {}
    func peerConnection(_ peerConnection: RTCPeerConnection, didRemove stream: RTCMediaStream) {}
    func peerConnectionShouldNegotiate(_ peerConnection: RTCPeerConnection) {}
    func peerConnection(_ peerConnection: RTCPeerConnection, didChange newState: RTCIceConnectionState) {
        if newState == .disconnected || newState == .failed || newState == .closed {
            workQueue.async { [weak self] in
                guard let self, !self.isStopped else { return }
                self.isAuthorized = false
                AssistSharedConfig.setState(.waiting)
            }
        }
    }
    func peerConnection(_ peerConnection: RTCPeerConnection, didChange newState: RTCIceGatheringState) {}
    func peerConnection(_ peerConnection: RTCPeerConnection, didGenerate candidate: RTCIceCandidate) {
        let payload: [String: Any] = [
            "type": "ice",
            "candidate": [
                "candidate": candidate.sdp,
                "sdpMid": candidate.sdpMid ?? "",
                "sdpMLineIndex": candidate.sdpMLineIndex,
            ],
        ]
        guard let data = try? JSONSerialization.data(withJSONObject: payload),
              let raw = String(data: data, encoding: .utf8)
        else { return }
        workQueue.async { [weak self] in
            self?.sendRawString(raw)
        }
    }
    func peerConnection(_ peerConnection: RTCPeerConnection, didRemove candidates: [RTCIceCandidate]) {}
    func peerConnection(_ peerConnection: RTCPeerConnection, didOpen dataChannel: RTCDataChannel) {}
}
