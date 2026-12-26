import SwiftUI
import VeroLEDUI

/// Raggruppa controlli Liquid Glass contigui perché si fondano e si animino insieme (`GlassEffectContainer` su iOS 26+).
struct VDGlassGroup<Content: View>: View {
    let spacing: CGFloat
    @ViewBuilder let content: () -> Content

    init(spacing: CGFloat = 8, @ViewBuilder content: @escaping () -> Content) {
        self.spacing = spacing
        self.content = content
    }

    var body: some View {
        if #available(iOS 26.0, *) {
            GlassEffectContainer(spacing: spacing) {
                content()
            }
        } else {
            content()
        }
    }
}

extension View {
    /// Applica Liquid Glass nativo Apple 2.1 (`iOS 26+`) su barre, pillole HUD e controlli flottanti.
    @ViewBuilder
    func vdLiquidGlass<S: Shape>(in shape: S, interactive: Bool = false, tint: Color? = nil) -> some View {
        if #available(iOS 26.0, *) {
            if let tint {
                if interactive {
                    self.glassEffect(.regular.tint(tint).interactive(), in: shape)
                } else {
                    self.glassEffect(.regular.tint(tint), in: shape)
                }
            } else if interactive {
                self.glassEffect(.regular.interactive(), in: shape)
            } else {
                self.glassEffect(.regular, in: shape)
            }
        } else {
            if let tint {
                self
                    .background(tint.opacity(0.24), in: shape)
                    .background(.ultraThinMaterial, in: shape)
            } else {
                self
                    .background(.ultraThinMaterial, in: shape)
            }
        }
    }

    /// CTA primaria a capsula in Liquid Glass (`buttonStyle(.glassProminent)` su iOS 26+).
    @ViewBuilder
    func vdGlassProminentAction(_ controlSize: ControlSize = .large) -> some View {
        if #available(iOS 26.0, *) {
            self
                .buttonStyle(.glassProminent)
                .buttonBorderShape(.capsule)
                .controlSize(controlSize)
        } else {
            self
                .buttonStyle(.borderedProminent)
                .buttonBorderShape(.capsule)
                .controlSize(controlSize)
        }
    }

    /// Azione secondaria neutra a capsula in Liquid Glass (`buttonStyle(.glass)` su iOS 26+).
    @ViewBuilder
    func vdGlassSecondaryAction(_ controlSize: ControlSize = .regular) -> some View {
        if #available(iOS 26.0, *) {
            self
                .buttonStyle(.glass)
                .buttonBorderShape(.capsule)
                .controlSize(controlSize)
        } else {
            self
                .buttonStyle(.bordered)
                .buttonBorderShape(.capsule)
                .controlSize(controlSize)
        }
    }

    /// Card contenuto Apple 2.1 senza bordini 1px grezzi: `ConcentricRectangle` su iOS 26+ con luce speculare superiore sottile.
    @ViewBuilder
    func vdConcentricSurface(_ fill: Color, highlight: Color, minimumRadius: CGFloat = 22) -> some View {
        let rim = LinearGradient(
            colors: [highlight, Color.clear],
            startPoint: .top,
            endPoint: .bottom
        )
        if #available(iOS 26.0, *) {
            let shape = ConcentricRectangle(corners: .concentric(minimum: .fixed(minimumRadius)), isUniform: true)
            self
                .background(fill, in: shape)
                .overlay(shape.stroke(rim, lineWidth: 0.75))
        } else {
            let shape = RoundedRectangle(cornerRadius: minimumRadius, style: .continuous)
            self
                .background(fill, in: shape)
                .overlay(shape.strokeBorder(rim, lineWidth: 0.75))
        }
    }
}
