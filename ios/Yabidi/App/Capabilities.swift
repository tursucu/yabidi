/// Hangi özelliklerin açık olduğu.
enum Capabilities {
    /// Fiş, ekstre ve döküm okuma. Bugün yalnızca örnek verilerde (sahte sonuçlarla) çalışır; gerçek veride sahte
    /// hareket eklenmesin diye kapalıdır. API'deki yapay zeka okuması gelince gerçek veride de açılır.
    static var documentReading: Bool { DataMode.current == .demo }
}
