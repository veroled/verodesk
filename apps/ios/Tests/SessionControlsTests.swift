import CoreGraphics
import XCTest
@testable import VeroDesk

final class SessionControlsTests: XCTestCase {
    func testDecidePasteSyncsNewiPhoneClipboardText() {
        var readCalled = false
        let decision = RemoteClipboardSync.decidePaste(
            hasStrings: true,
            currentChangeCount: 42,
            lastSyncedChangeCount: nil,
            readString: {
                readCalled = true
                return "https://veroled.it"
            }
        )
        XCTAssertTrue(readCalled)
        XCTAssertEqual(decision, .syncAndPaste("https://veroled.it"))
    }

    func testDecidePasteSkipsReadWhenPasteboardUnchangedSinceLastSync() {
        var readCalled = false
        let decision = RemoteClipboardSync.decidePaste(
            hasStrings: true,
            currentChangeCount: 42,
            lastSyncedChangeCount: 42,
            readString: {
                readCalled = true
                return "vecchio"
            }
        )
        XCTAssertFalse(readCalled, "Non deve rileggere UIPasteboard se changeCount non e' cambiato")
        XCTAssertEqual(decision, .pasteRemoteOnly)
    }

    func testDecidePasteSyncsAgainAfterNewCopyOniPhone() {
        let decision = RemoteClipboardSync.decidePaste(
            hasStrings: true,
            currentChangeCount: 43,
            lastSyncedChangeCount: 42,
            readString: { "nuovo testo" }
        )
        XCTAssertEqual(decision, .syncAndPaste("nuovo testo"))
    }

    func testDecidePasteFallsBackToRemoteWhenNoStringOrEmpty() {
        XCTAssertEqual(
            RemoteClipboardSync.decidePaste(
                hasStrings: false,
                currentChangeCount: 10,
                lastSyncedChangeCount: nil,
                readString: { "ignorato" }
            ),
            .pasteRemoteOnly
        )
        XCTAssertEqual(
            RemoteClipboardSync.decidePaste(
                hasStrings: true,
                currentChangeCount: 11,
                lastSyncedChangeCount: nil,
                readString: { "" }
            ),
            .pasteRemoteOnly
        )
    }

    func testZoomAllowsUpTo10xAndClampsBounds() {
        XCTAssertEqual(RemoteTouchSurface.maxZoomScale, 10.0)
        XCTAssertEqual(RemoteTouchSurface.clampedZoom(0.5), 1.0)
        XCTAssertEqual(RemoteTouchSurface.clampedZoom(6.5), 6.5)
        XCTAssertEqual(RemoteTouchSurface.clampedZoom(10.0), 10.0)
        XCTAssertEqual(RemoteTouchSurface.clampedZoom(14.0), 10.0)
    }

    func testPanClampAt10xAllowsReachingAllCorners() {
        let bounds = CGRect(x: 0, y: 0, width: 393, height: 760)
        let baseVideo = CGRect(x: 0, y: 269.5, width: 393, height: 221)
        let clamped = RemoteTouchSurface.clampedPanOffset(
            CGSize(width: 5000, height: -5000),
            scale: 10.0,
            baseVideoRect: baseVideo,
            in: bounds
        )
        // maxX = (393*10 - 393)/2 + 24 = 1768.5 + 24 = 1792.5
        // maxY = (221*10 - 760)/2 + 24 = 725 + 24 = 749
        XCTAssertEqual(clamped.width, 1792.5, accuracy: 0.1)
        XCTAssertEqual(clamped.height, -749.0, accuracy: 0.1)

        let at1x = RemoteTouchSurface.clampedPanOffset(
            CGSize(width: 100, height: 100),
            scale: 1.0,
            baseVideoRect: baseVideo,
            in: bounds
        )
        XCTAssertEqual(at1x, .zero)
    }

    func testAutoReconnectPolicyBackoffAndStops() {
        XCTAssertEqual(AutoReconnectPolicy.nextDelay(attempt: 0, userDisconnected: false, hadActiveSession: true, isAuthFailure: false), 1.0)
        XCTAssertEqual(AutoReconnectPolicy.nextDelay(attempt: 1, userDisconnected: false, hadActiveSession: true, isAuthFailure: false), 2.5)
        XCTAssertEqual(AutoReconnectPolicy.nextDelay(attempt: 2, userDisconnected: false, hadActiveSession: true, isAuthFailure: false), 4.0)
        XCTAssertNil(AutoReconnectPolicy.nextDelay(attempt: 3, userDisconnected: false, hadActiveSession: true, isAuthFailure: false))
        XCTAssertNil(AutoReconnectPolicy.nextDelay(attempt: 0, userDisconnected: true, hadActiveSession: true, isAuthFailure: false))
        XCTAssertNil(AutoReconnectPolicy.nextDelay(attempt: 0, userDisconnected: false, hadActiveSession: false, isAuthFailure: false))
        XCTAssertNil(AutoReconnectPolicy.nextDelay(attempt: 0, userDisconnected: false, hadActiveSession: true, isAuthFailure: true))
    }

    func testStartupAutoConnectRespectsOnlineAndManualDisconnect() {
        let online = VeroDevice(id: "1", code: "498288606", name: "VEROLED", os: "Windows", pin: "1234", hasPin: true, online: true)
        let offline = VeroDevice(id: "1", code: "498288606", name: "VEROLED", os: "Windows", pin: "1234", hasPin: true, online: false)

        XCTAssertEqual(
            StartupAutoConnect.targetDevice(devices: [online], preferredCode: "498288606", alreadyAttempted: false, userDisconnectedManually: false, isConnected: false)?.code,
            "498288606"
        )
        XCTAssertNil(StartupAutoConnect.targetDevice(devices: [offline], preferredCode: "498288606", alreadyAttempted: false, userDisconnectedManually: false, isConnected: false))
        XCTAssertNil(StartupAutoConnect.targetDevice(devices: [online], preferredCode: "498288606", alreadyAttempted: true, userDisconnectedManually: false, isConnected: false))
        XCTAssertNil(StartupAutoConnect.targetDevice(devices: [online], preferredCode: "498288606", alreadyAttempted: false, userDisconnectedManually: true, isConnected: false))
        XCTAssertNil(StartupAutoConnect.targetDevice(devices: [online], preferredCode: "498288606", alreadyAttempted: false, userDisconnectedManually: false, isConnected: true))
    }

    func testKeyboardTrackpadMathMovesAndClampsProportionallyToZoom() {
        let vp = CGSize(width: 393, height: 420)
        let video = CGSize(width: 2560, height: 1440)
        let at1x = KeyboardTrackpadMath.applyDelta(current: CGPoint(x: 0.5, y: 0.5), delta: CGSize(width: 40, height: 20), viewportSize: vp, videoSize: video, zoomScale: 1.0)
        let at5x = KeyboardTrackpadMath.applyDelta(current: CGPoint(x: 0.5, y: 0.5), delta: CGSize(width: 40, height: 20), viewportSize: vp, videoSize: video, zoomScale: 5.0)
        XCTAssertGreaterThan(at1x.x, 0.5)
        XCTAssertGreaterThan(at5x.x, 0.5)
        XCTAssertLessThan(at5x.x - 0.5, at1x.x - 0.5, "A zoom alto il passo normalizzato deve essere più fine")

        let clamped = KeyboardTrackpadMath.applyDelta(current: CGPoint(x: 0.95, y: 0.05), delta: CGSize(width: 5000, height: -5000), viewportSize: vp, videoSize: video, zoomScale: 1.0)
        XCTAssertEqual(clamped.x, 1.0)
        XCTAssertEqual(clamped.y, 0.0)
    }

    func testNewLocalizationKeysPresentInAllLanguages() {
        let keys = ["auto_connect", "auto_connect_desc", "auto_badge", "trackpad_bar_hint"]
        for lang in AppLanguage.allCases {
            let l10n = L10n(lang: lang)
            for k in keys {
                XCTAssertNotEqual(l10n.t(k), k, "Chiave mancante \(k) per \(lang)")
            }
        }
    }
}
