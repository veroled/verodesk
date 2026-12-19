import SwiftUI

@main
struct VeroDeskApp: App {
    @State private var store = AppStore()

    var body: some Scene {
        WindowGroup {
            RootContentView(store: store)
                .preferredColorScheme(.dark)
                .environment(\.layoutDirection, store.language.layoutDirection)
                .onOpenURL { url in
                    store.handleIncomingURL(url)
                }
        }
    }
}

struct RootContentView: View {
    @Bindable var store: AppStore

    var body: some View {
        ZStack {
            if store.rtc.isConnected {
                SessionView(store: store)
                    .transition(.opacity)
            } else {
                HomeView(store: store)
                    .transition(.opacity)
            }
        }
        .animation(.snappy(duration: 0.25), value: store.rtc.isConnected)
        .sheet(item: Binding(
            get: { store.activeSummary.map(SummarySheetItem.init) },
            set: { if $0 == nil { store.activeSummary = nil } }
        )) { item in
            SessionSummarySheet(
                summary: item.data,
                onReconnect: {
                    store.activeSummary = nil
                    store.rtc.retry()
                },
                onClose: {
                    store.activeSummary = nil
                }
            )
            .presentationDetents([.medium])
            .presentationDragIndicator(.visible)
        }
        .task {
            AscoltoArresti.condiviso.avvia()
            await store.bootstrap()
        }
    }
}

private struct SummarySheetItem: Identifiable {
    let id = UUID()
    let data: SessionSummaryData
}
