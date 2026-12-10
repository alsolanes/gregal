package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

/** Native settings routes. Each child has an explicit parent for toolbar/system Back: Configuració (Index) for all but the calendar and email without Google. */
enum class PrefsPage(val ca: String, val en: String) {
    Index("Preferències", "Preferences"),
    General("Perfil", "Profile"),
    Appearance("Personalització", "Personalisation"),
    Theme("Mode clar/fosc", "Light/dark mode"),
    Palette("Paleta i color", "Palette and colour"),
    Names("Noms dels ajudants", "Helper names"),
    Chats("Fons del xat", "Chat background"),
    About("Versió i actualitzacions", "Version and updates"),
    Notifications("Avisos", "Notifications"),
    Models("Models", "Models"),
    Provider("Proveïdor i clau", "Provider and key"),
    Images("Imatges", "Images"),
    Permissions("Permisos", "Permissions"),
    Connections("Connexions", "Connections"),
    Accounts("Comptes connectats", "Connected accounts"),
    CalendarMail("Calendari i correu", "Calendar and email"),
    Calendar("Google Calendar", "Google Calendar"),
    Mail("Gmail", "Gmail"),
    Briefing("Resum del matí", "Morning briefing"),
    Server("Servidor", "Server");

    fun title(lang: String) = if (lang == "en") en else ca

    // Un sol nivell sota Configuració: només el calendari i el correu sense Google en tenen dos.
    val parent: PrefsPage get() = when (this) {
        Calendar, Mail -> CalendarMail
        else -> Index
    }

    fun available(admin: Boolean) = this != Server || admin
}
