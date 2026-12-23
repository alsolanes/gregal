package demo

data class Message(val id: String, val author: String, val text: String)

class Chat {
    var messages = listOf<Message>()
    var unread = 0
    var firstVisible = 0
    var offset = 0

    fun receive(item: Message) {
        messages = messages + item
        unread++
        firstVisible = messages.lastIndex
    }

    fun open() {
        firstVisible = messages.lastIndex
    }

    fun removePending(id: String) {
        messages = messages.filterNot { it.id == id }
    }
}
