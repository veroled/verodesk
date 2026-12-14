import SwiftUI

/// Pittogramma V ufficiale certificato (coordinate esatte da brand/veroled/v-mark-mono.svg, viewBox 112.47 × 133.23)
struct VeroOfficialVMark: Shape {
    func path(in rect: CGRect) -> Path {
        let vw: CGFloat = 112.47
        let vh: CGFloat = 133.23
        let scale = min(rect.width / vw, rect.height / vh)
        let ox = rect.minX + (rect.width - vw * scale) / 2
        let oy = rect.minY + (rect.height - vh * scale) / 2

        func pt(_ x: CGFloat, _ y: CGFloat) -> CGPoint {
            CGPoint(x: ox + x * scale, y: oy + y * scale)
        }

        var path = Path()
        // Poligono 1: 0 1.12 35.37 93.56 42.67 74.48 15.16 1.12 0 1.12
        path.move(to: pt(0, 1.12))
        path.addLine(to: pt(35.37, 93.56))
        path.addLine(to: pt(42.67, 74.48))
        path.addLine(to: pt(15.16, 1.12))
        path.closeSubpath()

        // Poligono 2: 97.5 1.12 49.03 129.31 50.15 132.11 62.5 132.11 112.47 1.12 97.5 1.12
        path.move(to: pt(97.5, 1.12))
        path.addLine(to: pt(49.03, 129.31))
        path.addLine(to: pt(50.15, 132.11))
        path.addLine(to: pt(62.5, 132.11))
        path.addLine(to: pt(112.47, 1.12))
        path.closeSubpath()

        return path
    }
}
