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
}
