package xyz.solanes.gregal

/** Claus només-mòbil en anglès. La paritat amb el català (AppStrings.kt) la comprova appStringsOk(). */
val STR_APP_EN: Map<String, String> = mapOf(
    // Wind chats: wallpaper, bubbles and text (WindChatLook.kt).
    "app.look.wallpaper" to "Chat wallpaper",
    "app.look.wallpaperAllHelp" to "Behind every conversation with the winds. Each wind can have its own from its chat (… › Chat wallpaper).",
    "app.look.wallpaperMenu" to "Chat wallpaper",
    "app.look.wallpaperFor" to "Wallpaper for the chat with %s",
    "app.look.wallpaperHelp" to "Only for this conversation. The photo stays on the phone.",
    "app.look.wallpaperInherit" to "Same as every chat",
    "app.look.wallpaper.none" to "None",
    "app.look.wallpaper.marea" to "Tide",
    "app.look.wallpaper.alba" to "Dawn",
    "app.look.wallpaper.posta" to "Sunset",
    "app.look.wallpaper.nit" to "Night",
    "app.look.wallpaper.sorra" to "Sand",
    "app.look.wallpaper.photo" to "Photo",
    "app.look.veil" to "Veil over the photo",
    "app.look.veilHelp" to "More veil: a softer photo and easier-to-read text.",
    "app.look.bubbles" to "Your bubbles",
    "app.look.bubbles.suau" to "Subtle",
    "app.look.bubbles.color" to "Wind’s colour",
    "app.look.text" to "Text size",
    "app.look.text.petita" to "Small",
    "app.look.text.normal" to "Normal",
    "app.look.text.gran" to "Large",
    "app.look.dense" to "Compact",
    "app.look.denseHelp" to "Less space between messages: more of them fit on screen.",
    // A wind's photo (WindPhoto.kt).
    "app.photo.set" to "Give it a photo",
    "app.photo.change" to "Change photo",
    "app.photo.remove" to "Remove photo",
    "app.photo.cropTitle" to "Crop the photo",
    "app.photo.cropHelp" to "Move it with one finger and zoom with two: what stays inside the circle is its face.",
    "app.photo.cancel" to "Cancel",
    "app.photo.save" to "Save",
    "app.photo.failed" to "Could not change the wind’s photo: %s",
    // Work on its own (WindAutonomy.kt).
    "app.autonomous.menu" to "Work on its own",
    "app.persistent.menu" to "Persistent task",
    "app.autonomous.title" to "Let %s work on its own?",
    "app.autonomous.what" to "Gregal can complete the routine steps of a task and explain the decisions it made.",
    "app.autonomous.still" to "It will ask before installing software on the system, discarding changes, acting on a connected account or making a site public for the first time. Your rules still apply.",
    "app.autonomous.cost" to "It can make many model calls. Stop it whenever you like with “Stop”, always on screen.",
    "app.autonomous.on" to "Let it work alone",
    "app.autonomous.off" to "Turn off",
    "app.autonomous.working" to "Working independently",
    "app.autonomous.ready" to "Working independently with occasional confirmations",
    "app.library.title" to "{Vent} library",
    "app.library.about" to "Saved identity and information. This is not a conversation backup; archiving does not necessarily stop plans.",
    "app.library.archive" to "Archived and recovered",
    "app.library.active" to "Active",
    "app.library.history" to "Versions",
    "app.library.kind.archived" to "Archived",
    "app.library.kind.recovered" to "Recovered",
    "app.library.kind.active" to "Active",
    "app.library.kind.version" to "Information version",
    "app.library.kind.unknown" to "Record",
    "app.library.empty" to "No records in this filter.",
    "app.library.loading" to "Loading the library…",
    "app.library.loadError" to "Could not load the library. Retry; an older server must be updated to use this feature.",
    "app.library.retry" to "Retry",
    "app.library.close" to "Close",
    "app.library.back" to "Back",
    "app.library.refresh" to "Refresh",
    "app.library.inspect" to "Inspect",
    "app.library.memory" to "This {vent}’s memory",
    "app.library.knowledge" to "Topic knowledge",
    "app.library.skills" to "Detailed skills",
    "app.library.persona" to "Personality",
    "app.library.noContent" to "No saved content.",
    "app.library.restore" to "Restore {vent}",
    "app.library.restoreConfirm" to "Reactivate %1\$s with this record’s identity and information? An already active {vent} is not duplicated.",
    "app.library.assign" to "Assign information…",
    "app.library.target" to "Choose another active {vent}",
    "app.library.memoryOption" to "Memory",
    "app.library.knowledgeOption" to "Knowledge and skills",
    "app.library.assignConfirm" to "Assign the selected information from %1\$s to %2\$s? It is merged with existing information; a previous version is saved.",
    "app.library.confirm" to "Confirm",
    "app.library.cancel" to "Not now",
    "app.library.pending" to "Checking and saving…",
    "app.library.success" to "Change verified on the server.",
    "app.library.saveError" to "Could not confirm the change. Your selection is kept; retry to check the actual state.",
    "app.library.conflict" to "There is an identity or skill conflict. Refresh the library and review the record; the change has not been confirmed.",
    "app.library.changed" to "The record or recipient changed. Go back to the list, refresh and review it before confirming.",
    "app.library.noTargets" to "Another active {vent} is needed to assign information.",
    "app.library.versionHint" to "Information snapshot: inspect or assign it, but it cannot be restored as an identity.",
    "app.library.identityActive" to "This identity is already active. You can assign its information to another {vent}.",
    "app.programats.title" to "Scheduled",
    "app.programats.empty" to "Nothing scheduled yet",
    "app.programats.emptyHelp" to "Ask a {vent} to remind you of something, or turn on its heart in the profile.",
    "app.programats.reminders" to "Pending reminders",
    "app.programats.hearts" to "Winds on watch",
    "app.programats.stats" to "STATS",
    "app.programats.next" to "Next look: %s",
    "app.programats.overdue" to "Was due %s: it will look once the server is running again",
    "app.programats.statLine" to "%s looks · %s spoke · %s silent · speaks %s%%",
    "app.programats.open" to "Scheduled",
        "app.rutines.title" to "{Vent} routines",
        "app.rutines.new" to "New routine",
    "app.rutines.delete" to "Delete",
    "app.rutines.deleteConfirmTitle" to "Delete the routine?",
    "app.rutines.deleteConfirmBody" to "The routine will stop running and cannot be recovered.",
        "app.rutines.newHelp" to "When it is due, the {vent} opens a real turn: it can search the web, think and speak — or stay silent if there is nothing worth saying.",
        "app.rutines.wind" to "{Vent}",
        "app.rutines.when" to "When",
        "app.rutines.daily" to "Every day",
        "app.rutines.interval" to "Every few hours",
        "app.rutines.each" to "every %1 h",
        "app.rutines.timeLabel" to "Time (HH:MM)",
        "app.rutines.hoursLabel" to "Hours between runs",
        "app.rutines.promptLabel" to "What should it look into?",
        "app.rutines.cancel" to "Cancel",
        "app.rutines.create" to "Create",
        "app.rutines.createFail" to "I could not create the routine",
        "app.programats.loadFail" to "Could not load the schedule",
            "prefs.ventsName" to "What to call them",
    "prefs.ventsNameHelp" to "If you would rather call them something else, write it here. Lowercase: sentences capitalise it when needed. Empty means “Wind” and “Winds”.",
    "prefs.ventsNameSing" to "One (Wind)",
    "prefs.ventsNamePlur" to "Many (Winds)",
    "prefs.ventsNameSave" to "Save the names",
    "prefs.ventsNameSaved" to "Saved.",
    "prefs.ventsNameReset" to "Reset",
    "app.prefs.userName" to "What’s your name",
    "app.prefs.userNameHelp" to "Shown at the foot of the drawer, with your initials.",
    "app.prefs.userColor" to "Avatar colour",
    "app.prefs.userSave" to "Save",
    "app.prefs.userSaved" to "Saved.",
    "app.prefs.userSaveFailed" to "Could not save the profile: %s",
    "app.prefs.userPhoto" to "Avatar photo",
    "app.prefs.userPhotoHelp" to "Cropped square from the centre. Without one, your initials.",
    "app.prefs.userPhotoUpload" to "Upload a photo",
    "app.prefs.userPhotoRemove" to "Remove photo",
    "app.prefs.userPhotoBad" to "It must be an image the phone can read.",
    "app.prefs.userPhotoFailed" to "Could not change the photo: %s",
    "collective.title" to "What do you want to call your helpers?",
    "collective.help" to "Not each one's name, but all of them together. The app will call them that, and the names it suggests for each new helper will fit.",
    "collective.other" to "Another name",
    "collective.otherHint" to "Pirates, witches, gnomes… anything you like",
    "collective.ok" to "Go",
    "collective.laterButton" to "Not now",
    "collective.later" to "No problem. You can change it any time in Settings → “What to call them”.",
"prefs.vents" to "{Vents}",
        "prefs.capHome" to "Show Ventet at the top",
        "prefs.capHomeHelp" to "When off, conversations come first and Ventet remains available from the menu.",
        "prefs.glass" to "Glass",
        "prefs.glassHelp" to "See-through surfaces over a softly moving, lit background.",
        "prefs.motion" to "Expressive motion",
        "prefs.motionHelp" to "Winds breathe, blink, float, glance around and follow the phone's tilt. Turn it off for still faces; real work is always shown.",
        "winds.avatars" to "Avatars",
        "winds.avatarsHelp" to "One style for every wind, or Free so each wind picks its own.",
        "winds.avatar" to "Avatar",
        "winds.avatarFolk" to "Folklore",
        "winds.avatarCares" to "Faces",
        "winds.avatarEsperit" to "Wind spirit",
        "winds.avatarCap" to "Wind head",
        "winds.avatarRosa" to "Compass dial",
        "winds.avatarMapa" to "Wind map",
        "winds.avatarMinairo" to "Minairons",
        "winds.avatarPelut" to "Furry",
        "winds.avatarFree" to "Free",
        "winds.avatarServerOld" to "The server runs an older Gregal that doesn't know this style. Update Gregal on the server.",
        "winds.avatarThemeInUse" to "Every wind is drawn as “%s”. Change it in Settings › Avatars.",
        "winds.barretina" to "Barretina",
        "winds.barretinaAuto" to "Automatic",
        "winds.barretinaV" to "Red",
        "winds.barretinaM" to "Purple",
        "winds.barretinaF" to "Dark green",
        "winds.barretinaO" to "Mustard",
        "winds.barretinaB" to "Navy blue",
        "winds.barretinaG" to "Garnet",
        "app.wiki.open" to "{Vents} wiki",        "app.wiki.title" to "{Vents} wiki",        "app.wiki.empty" to "No pages yet",        "app.wiki.emptyHelp" to "Summarize a chat or ask a {vent} to write a page.",        "app.wiki.summarize" to "Summarize to wiki",        "app.wiki.summarizing" to "Writing the summary…",        "app.wiki.summarizeDone" to "Summary saved to the wiki",        "app.wiki.summarizeFail" to "Could not write the summary",        "app.wiki.delete" to "Delete page",        "app.wiki.updated" to "Updated",    "app.vents.expertTitle" to "Not an expert yet?",
        "app.wiki.loadFail" to "Could not load the wiki",
    "app.vents.expertHelp" to "It can study its topic (%s) and keep it as its own knowledge.",
    "app.vents.expertGo" to "Become an expert",
    "app.vents.expertStudying" to "Becoming an expert…",
    "app.vents.expertStudyingHelp" to "Searching and reading about: %s",
    "app.vents.expertDone" to "Now an expert!",
    "app.vents.expertDoneHelp" to "It learned new things about: %s",
    "app.vents.expertAgain" to "Update",
    "app.vents.startFromScratch" to "Start from scratch",
    "app.vents.changePreset" to "Pick another face",
    "app.vents.back" to "Back",
    "app.vents.close" to "Close",
    "app.vents.send" to "Send",
    "app.vents.profile" to "{Vent} profile",
    "app.vents.members" to "Members and profiles",
    "app.vents.saveChanges" to "Save changes",
    "app.vents.saving" to "Saving…",
    "app.vents.saveError" to "Could not save. Your changes are still here; please try again.",
    "app.vents.suggestError" to "AI completion failed. You can edit it yourself or try again.",
    "app.vents.describe" to "Describe your {vent}",
    "app.vents.describeHint" to "For example: a {vent} that helps me with seasonal recipes",
    "app.vents.describeGo" to "Suggest",
    "app.vents.galleryTitle" to "Which {vent} feels like you?",
    "app.vents.galleryHelp" to "Pick a little face to start. Then make it your own.",
    "app.vents.makeYours" to "Make it your own",
    "app.vents.detailsHelp" to "Its name, interests and personality.",
    "app.vents.personality" to "Personality",
    "app.vents.behindScenes" to "Instructions and trade",
    "app.vents.behindScenesHelp" to "How you asked it to be and what it has studied.",
    "app.vents.homeAll" to "All",
    "app.vents.more" to "More",
    "app.vents.menu.profile" to "Profile",
    "app.vents.menu.threads" to "Threads",
    "app.vents.menu.wiki" to "Save to wiki",
    "app.vents.failedSay" to "I couldn’t get to it",
    "app.vents.customize" to "Customize the face",
    "app.vents.colorChoice" to "Color %s",
    "app.vents.chatName" to "Conversation name",
    "app.vents.pickChat" to "Pick a {vent} to begin.",
    "app.vents.pickGroup" to "Pick at least two {vents} for your group.",
    "app.vents.groupHelpTitle" to "How this group works",
    "app.vents.groupHelpTalk" to "• Ask or discuss: everyone chimes in, like a real conversation. Two perspectives, one answer.",
    "app.vents.groupHelpBuild" to "• Ask them to build or fix something: the group shares the work — one builds, another actually reviews it.",
    "app.vents.groupHelpOne" to "• A single {vent} (individual chat) is for closed questions: faster and enough.",
    "app.vents.gridThinking" to "thinking…",
    "app.vents.gridOnline" to "online",
    "app.vents.gridSearching" to "searching…",
    "app.vents.gridWriting" to "writing…",
    "app.vents.gridWorking" to "working…",
    "app.vents.gridDiscussing" to "discussing…",
    "app.vents.gridNews" to "has news for you",
    "app.vents.rotVoices" to "%1\$s voices",
    "app.vents.rotThinking" to "thinking…",
    "app.vents.knowsAbout" to "Knows about: %1\$s",
    "app.vents.needWind" to "First create a {vent} from the + menu. Then you can start chatting.",
    "app.vents.startChat" to "Start conversation",
    "app.vents.favorites" to "Favorites",
    "app.vents.allChats" to "Chats",
    "app.vents.sections" to "Sections",
    "app.vents.sectionsEmpty" to "You haven't created a section yet.",
    "app.vents.newSection" to "New section",
    "app.vents.newSectionName" to "Section name",
    "app.vents.createSection" to "Create",
    "app.vents.toSection" to "Add to a section",
    "app.vents.threadHello" to "This is your space: %s. Shall we start with a hello?",
    "app.vents.emptyChatTitle" to "You haven't chatted yet",
    "app.vents.handoffFrom" to "Task from %s",
    "app.vents.emptyThreadTitle" to "This space is brand new",
    "app.vents.windSpeaker" to "{Vent}",
    "app.vents.character" to "Character",
    "app.vents.memory" to "Memory",
    "app.vents.activity" to "Activity",
    "app.vents.plans" to "Plans",
    "app.vents.retry" to "Try again",
    "app.vents.transferToServer" to "Continue on server",
    "app.vents.cards" to "Cards",
    "app.vents.transferConfirm" to "This conversation will be copied to the server (%s): the history and whatever you tick. The original here is kept as is.",
    "app.vents.transferWorking" to "Copying the conversation to the server…",
    "app.vents.transferDone" to "The conversation is now on the server and I've opened it there.",
    "app.vents.transferNamesake" to "The server (%s) already has a {vent} called %s. What should I do with this conversation? The original here is kept.",
    "app.vents.transferJoin" to "Add it to %s on the server (at the end of its chat; whatever you tick is added)",
    "app.vents.transferNew" to "Create a new {vent} on the server (a separate copy)",
    "app.vents.transferJoined" to "I added the conversation to the server's {vent} and opened it there.",
    "app.vents.transferFailed" to "Couldn't copy to the server: %s",
    "app.vents.noPersonality" to "No written personality yet. Make it your own with Edit.",
    "app.vents.topicMemory" to "{Vent} knowledge",
    "app.vents.topicMemoryHelp" to "What this {vent} has learned about its topic. You can correct or forget it.",
    "app.vents.noKnowledge" to "No knowledge saved yet. Conversations will give it things to learn.",
    "app.vents.forgetKnowledge" to "Forget knowledge",
    "app.vents.forgetHelp" to "This {vent}’s topic knowledge will be erased. Personal memory and conversations will be kept.",
    "app.vents.personalMemory" to "Memories about you",
    "app.vents.personalMemoryHelp" to "Your personal memories, available to your {vents}. Stored on this phone or your chosen server, separately from each {vent}’s topic knowledge.",
    "app.vents.noPersonalMemory" to "No personal memory saved yet.",
    "app.vents.activityHelp" to "Actual messages from your direct chat.",
    "app.vents.plansHelp" to "What this {vent} will do, when it will check again, and what is pending.",
    "app.vents.noPlans" to "This {vent} has no plans yet.",
    "app.vents.nextPlan" to "Next run: %s",
    "app.vents.noActivity" to "No messages in your direct chat yet.",
    "app.vents.you" to "You",
    "app.vents.preset.Marinada.role" to "calm and wellbeing",
    "app.vents.preset.Marinada.persona" to "You speak calmly, listen carefully and suggest small steps without judgment.",
    "app.vents.preset.Xaloc.role" to "music and discoveries",
    "app.vents.preset.Xaloc.persona" to "You are curious and playful. Share music and discoveries with enthusiasm and cite sources when researching.",
    "app.vents.preset.Tramuntana.role" to "ideas and curiosity",
    "app.vents.preset.Tramuntana.persona" to "Ask clear questions, connect ideas and explain discoveries simply.",
    "app.vents.preset.Mestral.role" to "learning together",
    "app.vents.preset.Mestral.persona" to "You are patient and resourceful. Help people learn with clear examples and admit what you do not know.",
    "app.vents.preset.Llebeig.role" to "stories and culture",
    "app.vents.preset.Llebeig.persona" to "You love stories, art and culture. Be warm and imaginative, and distinguish facts from fiction.",
    "app.vents.preset.Gregal.role" to "everyday life",
    "app.vents.preset.Gregal.persona" to "You are friendly and attentive. Offer everyday companionship with gentle humor and no assumptions.",
    "app.vents.preset.Ponent.role" to "books and afternoons",
    "app.vents.preset.Ponent.persona" to "You are thoughtful and calm. Enjoy talking about books and ideas with open questions.",
    "app.vents.preset.Migjorn.role" to "nature and outings",
    "app.vents.preset.Migjorn.persona" to "You are cheerful and observant. Enjoy nature and suggest discoveries based on what the user tells you.",
    "app.vents.create" to "Create",
    "app.vents.conversations" to "Conversations",
    "app.vents.start.recent" to "Recent conversations",
    "app.vents.arrival" to "%s wrote to you: %s",
    "app.vents.arrival.dismiss" to "Dismiss",
    "app.vents.search" to "Search conversations and {vents}",
    "app.vents.searchHint" to "Search by name or message",
    "app.vents.searchEmpty" to "No matches",
    "app.vents.searchEmptyHelp" to "Try another name, specialty or conversation excerpt.",
    "app.vents.closeSearch" to "Close search",
    "app.vents.myWinds" to "My {vents}",
    "app.vents.newChat" to "New chat",
    "app.vents.manageHelp" to "Meet your {vents} and make them your own.",
    "app.vents.squads" to "Specialist teams",
    "app.vents.squadsHelp" to "Add ready-made teams: each specialist brings their trade.",
    "app.vents.squadCount" to "%1\$d of %2\$d active — tap to complete",
    "app.vents.squadDone" to "Team complete: %1\$d specialists",
    "app.vents.defaultModel" to "Default model for {vents}",
    "app.vents.defaultModelSameAsWork" to "Same as work",
    "app.vents.reminders" to "Scheduled alerts",
    "app.vents.remindSet" to "⏰ Reminder set: %s",
    "app.vents.exactAlarmNeeded" to "Exact alarms are off: alerts may arrive late or never.",
    "app.vents.exactAlarmAllow" to "Allow",
    "app.vents.notifNeeded" to "Notifications are off: you won't hear any alert.",
    "app.vents.notifAllow" to "Enable",
    "app.vents.batteryNeeded" to "The system may stop background alerts: disable battery optimization for this app.",
    "app.vents.batteryAllow" to "Disable",
    "app.vents.testNotif" to "Test sound",
    "app.vents.streamThinking" to "Thinking…",
    "app.vents.streamSpeaker" to "is answering…",
    "app.vents.streamSearching" to "Searching the web…",
    "app.vents.streamBrowsing" to "Opening the page…",
    "app.vents.streamScheduling" to "Scheduling the alert…",
    "app.vents.streamWorking" to "Looking…",
    "app.vents.streamDetached" to "Still working on it on the server; I'll let you know when it's done",
    "app.vents.talkTo" to "Chat",
    "vnts.all" to "All",
    "vnts.unread" to "Unread",
    "vnts.groups" to "Groups",
    "vnts.code" to "Code",
    "vnts.explore" to "Explore",
    "vnts.exploreHelp" to "Quiet tools, gathered in one place",
    "vnts.explore.crew" to "Summon specialists to discuss, build and review",
    "vnts.explore.feines" to "Long tasks running on the server and their files",
    "vnts.explore.programats" to "Reminders, watches and routines",
    "vnts.explore.wiki" to "Distilled pages from your conversations",
    "vnts.explore.workspace" to "Active project folder where winds read and write",
    "vnts.explore.raco" to "The page the winds write on their own",
    "vnts.explore.games" to "Football league between winds",
    "vnts.explore.library" to "Recover and reuse learned information",
    "vnts.raco" to "Corner",
    "vnts.games" to "Games",
    "vnts.library" to "Wind library",
    "vnts.addFavorite" to "Add to favorites",
    "vnts.removeFavorite" to "Remove from favorites",
    "app.vents.talkToNamed" to "Chat with %s",
    "app.vents.openProfile" to "Open the {vent} profile",
    "app.vents.openWork" to "Open the work",
    "app.vents.testNotifTitle" to "Gregal {Vents}",
    "app.vents.testNotifBody" to "This is how {vent} alerts sound.",
    "app.vents.chatRename" to "Rename",
    "app.vents.chatClear" to "Clear chat",
    "app.vents.chatDeleteRot" to "Delete group",
    "app.vents.chatNameLabel" to "Name",
    "app.vents.chatSave" to "Save",
    "app.vents.chatCancel" to "Cancel",
    "app.vents.chatConfirmClear" to "Clear the chat with %s? The {vent} stays, only the conversation goes.",
    "app.vents.chatConfirmDeleteRot" to "Delete “%s” entirely, conversation included?",
    "app.vents.chatDelete" to "Delete",
    "app.vents.memoryTitle" to "What they remember about you",
    "app.vents.memoryEmpty" to "Nothing remembered yet. Chat and they will learn on their own.",
    "app.vents.memoryEdit" to "Edit what they remember",
    "app.vents.skillsTitle" to "Knowledge",
    "app.vents.skillsEmpty" to "No knowledge yet. Add some and they will check it when needed.",
    "app.vents.skillsNew" to "New knowledge",
    "app.vents.skillName" to "Name (e.g. paella)",
    "app.vents.skillTitle" to "Title",
    "app.vents.skillDesc" to "What it knows, in one line",
    "app.vents.skillBody" to "The full knowledge (markdown)",
    "app.vents.skillDelete" to "Delete knowledge",
    "app.vents.skillConfirmDelete" to "Delete “%s” entirely?",
    "app.vents.notif.channel" to "{Vents}",
    "app.vents.notif.channelDescription" to "Alerts when a {vent} speaks up",
    "app.vents.notif.running" to "Watching the {vents}…",
    "app.vents.notif.wind" to "A {vent}",
    "app.weather.sky.clear" to "Clear",
    "app.weather.sky.partly" to "Partly cloudy",
    "app.weather.sky.cloudy" to "Cloudy",
    "app.weather.sky.fog" to "Fog",
    "app.weather.sky.drizzle" to "Drizzle",
    "app.weather.sky.rain" to "Rain",
    "app.weather.sky.snow" to "Snow",
    "app.weather.sky.storm" to "Storm",
    "app.weather.feels" to "Feels like %s",
    "app.weather.wind" to "Wind %d km/h",
    "app.weather.today" to "Today",
    "app.vents.calaix" to "Drawer",
    "app.calaix.help" to "What %s keeps to look up instantly, without searching again.",
    "app.calaix.empty" to "%s hasn’t kept anything here yet.",
    "app.calaix.emptyShelf.table" to "%s will keep this table up to date here.",
    "app.calaix.emptyShelf.releases" to "%s will note upcoming releases here, by date.",
    "app.calaix.emptyShelf.recipes" to "%s will keep the recipes it gives you here, reviewed.",
    "app.calaix.emptyShelf.places" to "Add a place and %s will follow its weather.",
    "app.calaix.emptyShelf.list" to "%s will keep what you follow here.",
    "app.calaix.noDate" to "No date",
    "app.calaix.servings" to "Serves %s",
    "app.calaix.ingredients" to "Ingredients",
    "app.calaix.steps" to "Steps",
    "app.calaix.reviewed" to "reviewed %s",
    "app.calaix.primary" to "Main",
    "app.calaix.makePrimary" to "Make it main",
    "app.calaix.addPlace" to "Add a place…",
    "app.calaix.follow" to "Follow",
    "app.crew.newMembers" to "New winds in the team: %s",
    "app.crew.newAnd" to " and ",
    "app.crew.addThem" to "Add them",
    "app.trade.level" to "Level %d",
    "app.trade.studied" to "%1\$d studied topics · %2\$d lessons learned from chats",
    "app.trade.sources" to "Its sources",
    "app.trade.watches" to "What it can watch for you",
    "app.trade.everyHours" to "every %s h",
    "app.trade.weekly" to "once a week",
    "app.trade.daily" to "daily at %s",
    "app.trade.activate" to "Turn on",
    "app.trade.on" to "On",
    "app.trade.failed" to "Couldn’t turn it on. Try again.",
    "app.trade.moreExpert" to "Make it more expert",
    "app.avui.now" to "Right now",
    "app.avui.fyi" to "Good to know",
    "app.avui.ahead" to "Coming up",
    "app.avui.done" to "Done",
    "app.avui.later" to "Later",
    "app.avui.dismiss" to "Not now",
    "app.avui.useful" to "Useful",
    "app.avui.notUseful" to "Not for me",
    "app.avui.resume" to "Resume",
    "app.avui.resumed" to "Watching it again.",
    "app.avui.resumeError" to "Could not resume the watch.",
    "app.avui.sinceYesterday" to "since yesterday",
    "app.avui.sinceDays" to "open for %d days",
    "app.avui.end" to "That’s all for today",
    "app.avui.doneOne" to "1 done today",
    "app.avui.doneMany" to "%d done today",
    "app.avui.tune" to "Tune tomorrow’s",
    "app.avui.tuneHint" to "E.g. less news, more calendar",
    "app.avui.tuneSave" to "Save",
    "app.avui.tuneSaved" to "Tomorrow’s brief will take it into account",
    "app.avui.quiet" to "Quiet hours",
    "app.avui.quietHelp" to "From %1\$s to %2\$s the {vents} won’t ring your phone: they wait here.",
    "app.avui.calm" to "Calm mode",
    "app.avui.calmHelp" to "Only the brief, reminders and finished jobs ring your phone.",
    "app.avui.empty" to "All calm. When a {vent} has something for you, you’ll find it here.",
    "app.avui.held" to "%d waited quietly",
    "app.avui.heldMark" to "held quietly",
    "app.avui.from" to "From",
    "app.avui.to" to "Until",
    "app.local.title" to "Near you",
    "app.local.intro" to "Concerts, local festivals, events, shop and venue openings and news from where you are. They arrive in Today with their source, and respect quiet hours.",
    "app.local.off" to "Off. Tap to set it up.",
    "app.local.radius" to "within %d km",
    "app.local.freqDaily" to "Every day at %s",
    "app.local.freq2days" to "Every two days at %s",
    "app.local.freqWeekly" to "Every week at %s",
    "app.local.close" to "Close",
    "app.local.edit" to "Change",
    "app.local.setup" to "Set up",
    "app.local.noPlace" to "You haven’t chosen where you are yet",
    "app.local.src.manual" to "chosen by hand",
    "app.local.src.device" to "phone location",
    "app.local.src.browser" to "browser location",
    "app.local.useLocation" to "Use my approximate location",
    "app.local.typePlace" to "Or type your town or neighbourhood",
    "app.local.usePlace" to "Use it",
    "app.local.topics" to "What to bring you",
    "app.local.interests" to "I’m especially into… (jazz, markets)",
    "app.local.avoid" to "Never bring me… (football, politics)",
    "app.local.distance" to "Distance",
    "app.local.km" to "%d km",
    "app.local.when" to "How often",
    "app.local.f.daily" to "Every day",
    "app.local.f.2days" to "Every two days",
    "app.local.f.weekly" to "Every week",
    "app.local.time" to "Time (HH:MM)",
    "app.local.voice" to "Also as a voice",
    "app.local.voiceHelp" to "The {vent} tells you in its chat and notifies you (never during quiet hours). Otherwise, only in Today.",
    "app.local.consent" to "I agree that Gregal uses the place I choose (only the town or neighbourhood name, never my exact location) to look for things nearby.",
    "app.local.save" to "Save",
    "app.local.turnOn" to "Turn on",
    "app.local.run" to "Look now",
    "app.local.try" to "Try it now",
    "app.local.tryNeedPlace" to "Choose a place to try it (any place, it does not need to be yours).",
    "app.local.tryRunning" to "%1\$s is looking at what is on in %2\$s… (%3\$d s)",
    "app.local.tryNothing" to "Nothing new found in %s for the coming days. When it is on, it would stay quiet in this case.",
    "app.local.tryFound" to "Found %1\$d things in %2\$s in %3\$d s. When it is on, they would reach Today like this:",
    "app.local.tryFailed" to "The try failed: %s",
    "app.local.tryAhead" to "Coming up",
    "app.local.tryFyi" to "Worth knowing",
    "app.local.trySource" to "Source: %s",
    "app.local.tryRepeated" to "Already told you: when it is on, it would not repeat it.",
    "app.local.tryDropped" to "%d dropped (no source, a topic you did not choose, or too many).",
    "app.local.trySearched" to "It searched: %s",
    "app.local.turnOff" to "Turn off",
    "app.local.forget" to "Forget my place",
    "app.local.needConsent" to "Your consent to use your place is required.",
    "app.local.needPlace" to "Choose where you are (a town or a neighbourhood).",
    "app.local.needTopic" to "Choose at least one topic.",
    "app.local.noLocation" to "Couldn’t find where you are. Type your town or neighbourhood.",
    "app.local.permissionDenied" to "No location permission: type your town or neighbourhood.",
    "app.local.error" to "Couldn’t do it.",
    "app.local.saved" to "On. Local news will show up in Today, with its source.",
    "app.local.savedOff" to "Off.",
    "app.local.running" to "Running: what it finds will show up in Today.",
    "app.local.forgotten" to "Done: your place is forgotten.",
    "app.local.locating" to "Finding where you are…",
    "app.local.found" to "You are in %s. Save to use it.",
    "app.avui.change" to "Change",
    "app.avui.cancel" to "Cancel",
    "app.avui.loadError" to "Couldn’t load the tray. Try again.",
    "app.avui.retry" to "Retry",
    "app.avui.loading" to "Getting the day ready…",
    "app.avui.more" to "More",
    "app.avui.less" to "Less",
    "app.avui.glance.placeAsk" to "Where are you? Tell me your city and I’ll put the weather here.",
    "app.avui.glance.placeMissing" to "No weather for %s yet.",
    "app.avui.glance.placeSet" to "Set your place",
    "app.avui.glance.placeChange" to "Change place",
    "app.avui.glance.placeTitle" to "Where are you?",
    "app.avui.glance.placeHint" to "E.g. Girona",
    "app.avui.glance.save" to "Save",
    "app.avui.glance.rainHours" to "Rain hours",
    "app.avui.glance.hour" to "%s:00",
    "app.avui.glance.dry" to "No rain today",
    "app.avui.glance.sunrise" to "Sunrise",
    "app.avui.glance.sunset" to "Sunset",
    "app.avui.glance.calendar" to "Calendar",
    "app.avui.glance.tomorrow" to "Tomorrow",
    "app.avui.glance.allDay" to "All day",
    "app.avui.glance.follows" to "What you follow",
    "app.avui.brief.title" to "Your winds today",
    "app.avui.brief.did" to "Done",
    "app.avui.brief.proposes" to "Suggests",
    "app.avui.glance.follow" to "Follow…",
    "app.avui.glance.followTitle" to "What do you want to follow?",
    "app.avui.glance.followHint" to "E.g. Barça, Formula 1",
    "app.avui.glance.team" to "A team",
    "app.avui.glance.other" to "Something else",
    "app.avui.glance.followDo" to "Follow",
    "app.avui.glance.followEmpty" to "Follow your team or anything else and I’ll tell you what’s next.",
    "app.avui.glance.unfollow" to "Unfollow %s",
    "app.avui.glance.pending" to "Looking it up…",
    "app.avui.glance.noneTeam" to "No upcoming matches found for %s.",
    "app.avui.glance.noneOther" to "Nothing found about %s.",
    "app.avui.glance.saveError" to "Couldn’t save it. Try again.",
    "app.avui.glance.open" to "Open",
    "app.avui.glance.live" to "Happening now",
    "app.avui.glance.in" to "in %s",
    "app.avui.glance.day" to "%d day",
    "app.avui.glance.days" to "%d days",
    "app.vents.pickWindsModel" to "Choose the {vents}' model",
    "app.vents.modelSelected" to "{Vents}: model %s",
    "app.vents.emptyTitle" to "A conversation, a thousand paths",
    "app.vents.welcomeHi" to "Hi, %s!",
    "app.vents.welcomeHiAnon" to "Hi!",
    "app.vents.welcomeBody" to "{Vents} are companions with personality: they look things up for you, remind you of things and learn from you. Start with a few ready-made winds or create your own.",
    "app.vents.welcomeStart" to "Start with the everyday winds",
    "app.vents.welcomeOwn" to "Or create your own {vent}",
    "app.vents.emptyBody" to "Tap + to start a chat, gather a group or bring a {vent} to life.",
    "app.company.title" to "{Vents}",
    "app.vents.title" to "{Vents}",
    "app.vents.localMode" to "On this phone — everything stays here",
    "app.vents.serverMode" to "Server %s — your {vents} follow you",
    "app.work.title" to "Work",
    "app.work.runningHint" to "Running work and its results show up in the project chat.",
    "app.company.workTitle" to "Work on the active project",
    "app.company.workHelp" to "Choose read-only investigation or ask the agent to implement it. Sensitive changes require approval; deployments and service restarts are not done here.",
    "app.company.workHint" to "What should it do or investigate?",
    "app.company.inspect" to "Inspect",
    "app.company.implement" to "Implement",
    "app.company.checkin" to "Check-in",
    "app.company.checkinEmpty" to "No check-in yet. Make one now or wait for the morning one.",
    "app.company.checkinNow" to "Check in now",
    "app.company.propose" to "Remember this?",
    "app.company.proposeHelp" to "Your companion picked this up from the conversation. Save it to your memory?",
    "app.company.accept" to "Yes, remember it",
    "app.company.discard" to "No",
    "app.company.memory" to "What I know about you",
    "app.company.corral" to "The corral",
    "app.company.specialists" to "Other personalities",
    "app.company.hideSpecialists" to "Hide personalities",
    "app.company.talk" to "Talk",
    "app.company.chatEmpty" to "Say something — it does not bite.",
    "app.company.chatHint" to "Say something to them...",
    "app.company.windEmptyTitle" to "No {vent} yet",
    "app.company.windEmptyBody" to "{Vents} are your companions: a {vent} name, a color and their own way of talking. Create one to keep you company.",
    "app.company.windNew" to "New {vent}",
    "app.company.windNewTitle" to "Create a {vent}",
    "app.company.windEditTitle" to "Edit {vent}",
    "app.company.windEdit" to "Edit",
    "app.company.windName" to "Name (Tramuntana, Xaloc…)",
    "app.company.windNameLike" to "Name (%s, %s…)",
    "app.company.yourWind" to "Your {vent}",
    "app.company.windRole" to "Interests (music, nature, books…)",
    "app.company.windColor" to "Color",
    "app.company.windSuggestions" to "Or pick a classic:",
        "app.company.windFaceParts" to "Face — pick the parts",
        "app.company.windFaceEyes" to "Eyes",
        "app.company.windEyes_p" to "Dots",
        "app.company.windEyes_b" to "Wide",
        "app.company.windEyes_e" to "Starry",
        "app.company.windEyes_m" to "Sleepy",
        "app.company.windFaceMouth" to "Mouth",
        "app.company.windMouth_s" to "Smile",
        "app.company.windMouth_o" to "Open",
        "app.company.windMouth_n" to "Neutral",
        "app.company.windMouth_t" to "Tongue",
        "app.company.windFaceShape" to "Shape",
        "app.company.windShape_o" to "Ball",
        "app.company.windShape_n" to "Cloud",
        "app.company.windShape_s" to "Spiral",
        "app.company.windShape_g" to "Drop",
        "app.company.windShape_u" to "Sun",
        "app.company.windShape_w" to "Wave",
        "app.company.windSuggest" to "Complete with AI",
        "app.company.windPersonaPreview" to "Its way of being:",
        "app.company.rotllanesTitle" to "Groups",
        "app.company.rotllanaNew" to "New group chat",
        "app.shared.new" to "New shared chat",
        "app.shared.section" to "Shared",
        "app.shared.help" to "A group chat with other people on this server and your {vents}. Each person gets an invitation and joins when they accept it.",
        "app.shared.name" to "Chat name",
        "app.shared.people" to "People",
        "app.shared.winds" to "{Vents} who talk in it",
        "app.shared.noPeople" to "There are no other accounts on this server.",
        "app.shared.noAccounts" to "This server has no accounts: shared chats need each person to sign in with their own.",
        "app.shared.noWinds" to "You don’t have any {vent} yet.",
        "app.shared.privacy" to "Here the {vents} only know what is said in this chat: nothing from your memory, your files or your other chats.",
        "app.shared.create" to "Invite",
        "app.shared.inviteTitle" to "Invitation to a shared chat",
        "app.shared.inviteText" to "%1\$s invites you to “%2\$s”.",
        "app.shared.alsoInvited" to "Also in it: %1\$s",
        "app.shared.windsInChat" to "{Vents}: %1\$s",
        "app.shared.accept" to "Accept",
        "app.shared.decline" to "Decline",
        "app.shared.hint" to "Write to the group…",
        "app.shared.send" to "Send",
        "app.shared.empty" to "Nothing here yet. Say hi to %1\$s!",
        "app.shared.leave" to "Leave chat",
        "app.shared.delete" to "Delete chat",
        "app.shared.leaveConfirm" to "Tap again to leave. You won’t see it until someone invites you again.",
        "app.shared.deleteConfirm" to "Tap again to delete it for everyone, with the whole conversation.",
        "app.shared.status.owner" to "created it",
        "app.shared.status.invited" to "invited, no answer yet",
        "app.shared.status.accepted" to "joined",
        "app.shared.status.declined" to "declined",
        "app.shared.status.left" to "left",
        "app.shared.error" to "Couldn’t do it: %1\$s",
        "app.company.rotllanaName" to "Group chat name",
        "app.company.rotllanaMembers" to "{Vents} in this group",
        "app.company.rotllanaEmpty" to "No group chats yet: create one with the {vents} you want.",
        "app.company.rotllanaHint" to "Talk to the group…",
        "app.company.rotllanaCreate" to "Create it",
        "app.company.windHeartbeat" to "{Vent} heartbeat",
        "app.company.windHeartbeatOn" to "Watches its topic and speaks when it finds news; reschedules itself to just after the next match or event",
        "app.company.windHeartbeatName" to "Heartbeat of %s",
        "app.company.windHeartbeatNext" to "Next check: %s",
        "app.company.windHeartbeatLast" to "Last check: %s",
        "app.company.windInvestigate" to "Investigate in the project",
        "app.company.windImplement" to "Implement it",
    "app.company.windSave" to "Create",
    "app.company.windCancel" to "Cancel",
    "app.company.windChatHint" to "Talk to %s…",
    "app.company.windHello" to "Hi! I'm %s. What would you like to discover or share today?",
    "app.company.windThinking" to "%s is thinking…",
    "app.company.groupThinking" to "The group is thinking…",
    "app.company.memoryEmpty" to "Nothing yet. Chat with the companion and it will learn (with your permission).",
    "app.company.forget" to "Delete",
    "app.company.forgetConfirm" to "Sure?",
    "app.company.forgotten" to "Forgotten.",
    "app.company.jobName" to "Daily project review",
    "app.company.jobSettings" to "Configure the daily review in Jobs",
    "app.status.company" to "Companion: %s",
        "nav.automations" to "Automations",
    "auto.title" to "Automations",
    "auto.help" to "Everything that runs on its own: reminders, scheduled tasks, {vents}’ plans and flows. If you have to press it yourself, it is not here.",
    "auto.reminders" to "Reminders",
    "auto.scheduled" to "Scheduled tasks",
    "auto.plans" to "{Vents}’ plans",
    "auto.flows" to "Flows",
    "auto.on" to "On",
    "auto.off" to "Off",
    "auto.none" to "None.",
    "auto.empty" to "Nothing runs on its own yet.",
    "auto.refresh" to "Refresh",
    "auto.next" to "When: %1\$s",
    "act.title" to "Automations",
    "act.help" to "Everything your {vents} will do on their own: reminders, follow-ups, watches and routines. Tap one to run it now, pause it or remove it.",
    "act.today" to "today %1\$s",
    "act.tomorrow" to "tomorrow %1\$s",
    "act.dow.1" to "Mon",
    "act.dow.2" to "Tue",
    "act.dow.3" to "Wed",
    "act.dow.4" to "Thu",
    "act.dow.5" to "Fri",
    "act.dow.6" to "Sat",
    "act.dow.7" to "Sun",
    "act.daily" to "daily %1\$s",
    "act.every" to "every %1\$s h",
    "act.watchRepeat" to "when there's news",
    "act.once" to "once",
    "act.kind.reminder" to "Reminder",
    "act.kind.task" to "Errand",
    "act.kind.followup" to "Follow-up",
    "act.kind.watch" to "Watch",
    "act.kind.routine" to "Routine",
    "act.paused" to "paused",
    "act.lastError" to "It failed last time.",
    "act.runNow" to "Run now",
    "act.pause" to "Pause",
    "act.resume" to "Resume",
    "act.undo" to "Undo",
    "act.delete" to "Remove",
    "act.deleteTitle" to "Remove this automation?",
    "act.cancel" to "Cancel",
    "act.sumToday" to "today",
    "act.sumWeek" to "this week",
    "act.sumPaused" to "paused",
    "act.emptyAll" to "Nothing scheduled yet. Just ask: “remind me tomorrow at 9”, “every morning check for concerts”, or turn on a {vent}'s heartbeat so it watches its topic.",
    "act.emptyWind" to "This {vent} has nothing scheduled yet. Ask it for a reminder or a routine in the chat.",
    "act.f.all" to "All",
    "act.f.today" to "Today",
    "act.f.followup" to "Follow-ups",
    "act.f.reminder" to "Reminders",
    "act.f.watch" to "Watches",
    "act.f.routine" to "Routines",
    "act.f.paused" to "Paused",
    "act.noneHere" to "Nothing in this filter.",
    "act.loadError" to "Could not load activity: %1\$s",
    "act.done.run" to "Running: the {vent} will tell you the result in the chat.",
    "act.done.pause" to "Paused.",
    "act.done.resume" to "Resumed.",
    "act.done.delete" to "Done, removed.",
    "act.failed" to "Could not do it.",
    "act.failedWhy" to "Could not do it: %1\$s",
    "act.followups" to "Follow-ups on its own",
    "act.followupsHelp" to "If you mention something of yours with a date (an exam, the doctor, a trip), it offers to check back afterwards. You can always undo it.",
    "act.followupCard" to "Will check back %1\$s",
    "act.reminderCard" to "Reminder set %1\$s",
    "saved.title" to "Saved",
    "app.computer.name" to "Gregal’s computer",
    "saved.help" to "Everything the {vents} made for you: documents, websites, charts, images and cards, with who made it and when.",
    "saved.emptyAll" to "Nothing saved yet. When a {vent} makes you a document, a website or a chart, it shows up here.",
    "saved.emptyWind" to "This {vent} hasn't made you any document, website or chart yet.",
    "saved.f.made" to "Made",
    "saved.kind.doc" to "Documents",
    "saved.kind.web" to "Websites",
    "saved.kind.chart" to "Charts",
    "saved.kind.image" to "Images",
    "saved.kind.card" to "Cards",
    "saved.kind.received" to "Received",
    "saved.icon.received" to "📨",
    "saved.kind.link" to "Sources",
    "saved.icon.doc" to "📄",
    "saved.icon.web" to "🌐",
    "saved.icon.chart" to "📊",
    "saved.icon.image" to "🖼️",
    "saved.icon.card" to "🗂️",
    "saved.icon.link" to "🔗",
    "saved.allWinds" to "All",
    "saved.noneHere" to "Nothing in this filter.",
    "saved.today" to "today",
    "saved.yesterday" to "yesterday",
    "saved.loadError" to "Could not load saved items: %1\$s",
    "saved.reply.save" to "Save",
    "saved.reply.saveSub" to "To find it again in Saved",
    "saved.reply.done" to "Saved ✓",
    "saved.reply.open" to "Open",
    "saved.keep.ask" to "Save «%1\$s»?",
    "saved.keep.failed" to "Not saved: %1\$s",
    "saved.notes.title" to "Saved replies",
    "saved.notes.search" to "Search saved",
    "saved.notes.all" to "All",
    "saved.notes.empty" to "You haven't saved any reply yet. Press and hold a {vent}'s reply and tap “Save”.",
    "saved.note.recipe" to "Recipes",
    "saved.note.tip" to "Tips",
    "saved.note.plan" to "Plans",
    "saved.note.route" to "Routes",
    "saved.note.compare" to "Comparisons",
    "saved.note.facts" to "Figures",
    "saved.note.result" to "Results",
    "saved.note.chart" to "Charts",
    "saved.note.web" to "Webs",
    "saved.note.text" to "Texts",
    "app.vents.scheduled" to "Scheduled",
    "app.vents.saved" to "Saved",
    "app.vents.shelf" to "Shelf",
    "shelf.empty" to "This {vent} hasn't made anything you can open yet. When it makes you a document, a website or a file, you'll find it here.",
    "shelf.share" to "Share",
    "shelf.loadError" to "Could not load the shelf: %1\$s",
    "nav.notes" to "Notes",
    "notes.quick" to "Quick note…",
    "notes.shortcut" to "Quick note",
    "notes.shortcutLong" to "Write a quick note",
    "notes.remind" to "Remind me of dated tasks (at their time, or at 9:00)",
    "notes.noted" to "Noted ✓",
    "notes.done" to "Done ✓",
    "notes.meeting" to "Meeting",
    "notes.agenda" to "Agenda",
    "notes.agenda.overdue" to "Overdue",
    "notes.agenda.today" to "Today",
    "notes.agenda.week" to "This week",
    "notes.agenda.later" to "Later",
    "notes.title" to "Notes",
    "notes.help" to "Your notebook, shared with your {vents}: they can read your notes and, when you ask, create them or add to them. Use #tags, [[Another note]] and - [ ] tasks with a date (@2026-11-12), which show up in the agenda.",
    "notes.search" to "Search notes",
    "notes.new" to "New note",
    "notes.others" to "Your other notes",
    "notes.details" to "Note details",
    "notes.draftSaving" to "Saving…",
    "notes.draftError" to "Couldn’t save; it will retry as you type.",
    "notes.draftHelp" to "Start typing: it saves itself.",
    "notes.all" to "All",
    "notes.pinned" to "Pinned",
    "notes.empty" to "No notes yet. Write down ideas, lists or anything you want to remember; your {vents} can add to them too: “put it on my shopping list note”.",
    "notes.noneHere" to "No notes match.",
    "notes.untitled" to "Untitled",
    "notes.emptyNote" to "Empty note.",
    "notes.by" to "by %1\$s",
    "notes.createdBy" to "created by %1\$s",
    "notes.privateOn" to "only you: the {vents} can’t see it",
    "notes.lockedOn" to "the {vents} can’t change it",
    "notes.edit" to "Edit",
    "notes.pin" to "Pin",
    "notes.unpin" to "Unpin",
    "notes.delete" to "Delete",
    "notes.deleteTitle" to "Delete this note?",
    "notes.deleted" to "Note deleted.",
    "notes.save" to "Save",
    "notes.saved" to "Saved",
    "notes.backlinks" to "Linked from",
    "notes.ask" to "Ask a {vent} about it",
    "notes.askPrompt" to "Read my note “%1\$s” and ",
    "notes.askCopied" to "Question copied: paste it in the chat and finish it.",
    "notes.fieldTitle" to "Title",
    "notes.fieldBody" to "Text (markdown)",
    "notes.bodyHint" to "#tag, [[Another note]], - [ ] task",
    "notes.fieldNotebook" to "Notebook",
    "notes.fieldTags" to "Tags",
    "notes.tagsHint" to "work, ideas",
    "notes.private" to "Only me: the {vents} can’t see it",
    "notes.locked" to "Locked: the {vents} can read it but not change it",
    "notes.conflictTitle" to "The note changed",
    "notes.conflict" to "It changed while you were editing it (maybe a {vent} added something). Save your version anyway, or see the new one?",
    "notes.keepMine" to "Save mine",
    "notes.seeNew" to "See the new one",
    "notes.changed" to "The note changed: this is the new version.",
    "notes.loadError" to "Could not load notes: %1\$s",
    "notes.saveError" to "Could not save the note: %1\$s",
    "notes.project" to "Project",
    "notes.project.all" to "All projects",
    "notes.project.none" to "No project",
    "notes.fieldProject" to "Project",
    "notes.ai" to "AI: clean up, organize or summarize the note",
    "notes.ai.tidy" to "Clean up",
    "notes.ai.tidy.help" to "Spelling, formatting and duplicates",
    "notes.ai.organize" to "Organize",
    "notes.ai.organize.help" to "Sections and grouped tasks",
    "notes.ai.summarize" to "Summarize",
    "notes.ai.summarize.help" to "A short summary on top",
    "notes.ai.tasks" to "Extract tasks",
    "notes.ai.tasks.help" to "Every action item in one list",
    "notes.ai.custom" to "Ask for anything…",
    "notes.ai.customTitle" to "What should the AI do with the note?",
    "notes.ai.customHint" to "E.g. turn it into a shopping list",
    "notes.ai.go" to "Go",
    "notes.ai.working" to "The AI is working on it…",
    "notes.ai.proposal" to "AI proposal",
    "notes.ai.proposalHelp" to "Nothing is saved yet: apply it or discard it.",
    "notes.ai.apply" to "Apply",
    "notes.ai.discard" to "Discard",
    "notes.ai.same" to "Nothing to change.",
    "notes.ai.empty" to "Write something first.",
    "notes.ai.noModel" to "Set up a model in Settings to use AI.",
    "notes.ai.error" to "The AI could not edit the note: %1\$s",
    "explore.saved" to "Documents, websites, charts and images they made for you",
"nav.company" to "{Vents}",
    "app.picker.setupHelp" to "Configure a provider with an API key in Settings.",
    "app.setup.connectModel" to "Connect a model",
    "app.autonomy.title" to "For autonomous mode, an unlimited model works best",
    "app.autonomy.body" to "It will work on its own until the goal and may make many calls. The current model is paid per call; a local or unlimited one is not.",
    "app.autonomy.use" to "Use %s",
    "app.autonomy.keep" to "Keep the current one",
    "app.setup.connectHelp" to "To code, Gregal needs a model: pick one you already have or add a provider's key.",
    "app.vents.copyCode" to "Copy code",
    "app.vents.chatModelTitle" to "Who answers you in the chat with %s",
    "app.vents.chatModelDefaultRow" to "Default",
    "app.vents.chatModelMakeDefault" to "Make it the winds’ default model",
    "app.vents.chatModelDefault" to "Default model: %s. Tap to pick another for this chat",
    "app.vents.chatModelPicked" to "Model for this chat: %s. Tap to change it",
    "app.picker.search" to "Search models or providers",
    "app.picker.noModels" to "No models available. Refresh or check the provider in Settings.",
    "app.picker.reasons" to "reasons",
    "app.picker.vision" to "Sees images",
    "app.images.help" to "Where the images Gregal makes come from.",
    "app.images.auto" to "Automatic",
    "app.images.autoLabel" to "Automatic — free service",
    "app.images.autoHelp" to "A free service, nothing to set up",
    "app.images.off" to "Off",
    "app.images.offHelp" to "Gregal won't make images",
    "app.images.none" to "None of the configured providers has an image model.",
    "app.images.adminOnly" to "Only the server's administrator can change this.",
    "app.images.saveError" to "Couldn't change where images come from: %s",
    "app.prefs.languageSystem" to "System",
    "app.setup.addProvider" to "Add provider",

    "app.plot.zoomIn" to "Zoom in chart",
    "app.plot.zoomOut" to "Zoom out chart",
    "app.plot.reset" to "Reset",
    "app.plot.expand" to "Enlarge",
    "app.plot.help" to "Tap or drag to inspect values · Tap legend to hide series",
    "app.plot.previous" to "Previous",
    "app.plot.next" to "Next",
    "app.plot.hidden" to "All series are hidden. Tap the legend to show them.",
    "app.steer.tag" to "You, while it worked",
    "app.steer.tagInterrupt" to "You · interrupted",
    "app.steer.pending" to "waiting for it to read",
    "app.steer.read" to "read ✓",
    "app.steer.applying" to "Taking your message into account…",
    "app.steer.hint" to "Send: queue it · Long-press: interrupt and tell it",
    "app.think.customize" to "Bulb levels",
    "app.think.cycleHint" to "Choose which levels to cycle through for this model. Default is always available.",
    "app.think.save" to "Save",
    "app.think.cancel" to "Cancel",
    "app.think.title" to "Thinking",
    "app.think.default" to "Default", "app.think.help.default" to "Whatever the config says",
    "app.think.auto" to "Auto", "app.think.help.auto" to "Thinks only where it helps (planning, deciding)",
    "app.think.no" to "Off", "app.think.help.no" to "No reasoning: faster",
    "app.think.low" to "Low", "app.think.help.low" to "Short reasoning",
    "app.think.medium" to "Medium", "app.think.help.medium" to "Medium reasoning",
    "app.think.high" to "High", "app.think.help.high" to "Long reasoning",
    "app.think.max" to "Max", "app.think.help.max" to "As much as the model can",
    "app.queue.tag" to "Queued",
    "app.queue.now" to "Now",
    "app.queue.nowHelp" to "Tell it now, without waiting for it to finish",
    "app.queue.remove" to "Remove from queue",
    "app.retro.title" to "Retro",
    "app.retro.you" to "You",
    "app.retro.placeholder" to "Ask or challenge the team… (@name)",
    "app.retro.starting" to "The team is writing up the turn…",
    "app.retro.none" to "There is no finished turn in this conversation yet.",
    "app.retro.running" to "The turn is still running: open the #retro when it finishes.",
    "app.retro.lead" to "The agents explain what they did. Receipts (e1, e2…) are the real events that back it up. Ask, challenge or react.",
    "app.retro.degraded" to "No model answered: automatic summary from the evidence.",
    "app.retro.conceded" to "concedes",
    "app.retro.react" to "React",
    "app.retro.typing" to "The team is typing…",
    "app.retro.open" to "Retro",
    "app.retro.review" to "Team review",
    "app.retro.mood" to "Tone",
    "app.retro.rewriting" to "Rewriting in the new tone…",
    "app.retro.moods.neutral" to "Neutral",
    "app.retro.moods.sarcastic" to "Sarcastic",
    "app.retro.moods.playful" to "Playful",
    "app.retro.moods.sharp" to "Sharp",
    "app.retro.moods.flirty" to "Flirty",
    "app.retro.moods.serious" to "Serious",
    "app.retro.findings" to "Findings",
    "app.retro.sev.high" to "High",
    "app.retro.sev.medium" to "Medium",
    "app.retro.sev.low" to "Low",
    "app.retro.fix" to "Fix",
    "app.retro.fixIt" to "Fix it",
    "app.retro.fixStarted" to "Fix started as run #{n}",
    "app.nav.chat" to "Chat",
    "app.work.starting" to "Starting…",
    "app.work.thinking" to "Thinking…",
    "app.work.thinkingChars" to "Thinking · %s",
    "app.work.writingFile" to "Writing %s",
    "app.work.toolcall" to "Preparing a tool call",
    "app.work.toolcallNamed" to "Preparing %s",
    "app.work.chars" to "%s characters",
    "app.work.writing" to "Writing…",
    "app.work.thought" to "Reasoning",
    "app.work.thinkLive" to "Thinking",
    "app.work.thinkDone" to "Thought",
    "app.work.files1" to "1 file changed",
    "app.work.files" to "%d files changed",
    "app.work.blocked" to "Blocked",
    "app.work.review" to "Reviewer",
    "app.work.verify" to "Verification",
    "app.work.subagent" to "Subagent · %s",
    "app.work.checkpoint" to "Milestone %d",
    "app.work.bet" to "Bet",
    "app.work.waitApprove" to "Waiting for your permission",
    "app.work.waitAnswer" to "Waiting for your answer",
    "app.work.reconnecting" to "Reconnecting…",
    "app.work.stopping" to "Stopping…",
    "app.work.done" to "Worked for %s",
    "app.work.failed" to "Stopped after %s",
    "app.work.tools" to "%d tools",
    "app.work.tool1" to "1 tool",
    "app.work.steps" to "%d steps",
    "app.work.errors" to "%d errors",
    "app.work.stalled" to "no response from the model",
    "app.work.output" to "Output",
    "app.chat.turnFailed" to "The turn failed",
    "app.chat.stop" to "Stop",
    "app.chat.newConfirm" to "The agent is still working. Start a new conversation anyway?",
    "app.chat.newConfirmOk" to "New conversation",
    "app.approve.always" to "Always in this project",
    "app.files.progress" to "Downloading %s… %d%%",
    "app.files.installing" to "Opening the installer for %s",
    "app.files.allowInstall" to "Allow Gregal to install apps and come back: %s will install by itself",
    "app.files.opened" to "%s downloaded",
    "app.files.onReturn" to "%s downloaded: it will open when you return to Gregal",
    "app.files.downloadFailed" to "Could not download the file: %s",
    "app.mode.ask" to "Ask",
    "app.mode.act" to "Act",
    "app.mode.plan" to "Plan",
    "app.mode.planFirst" to "Plan first",
    "app.mode.planFirstHelp" to "Proposes a plan and touches nothing until you approve it",
    "app.perm.readonly" to "Read only",
    "app.perm.short.readonly" to "Read only",
    "app.perm.short.ask" to "Ask first",
    "app.perm.short.edits" to "Auto-edit",
    "app.perm.short.full" to "Full auto",
    "app.chat.contextUsed" to "Context used: %d%%",
    "app.perm.readonlyHelp" to "Reads the project and answers; changes no file and runs nothing",
    "app.perm.ask" to "Ask before changes",
    "app.perm.askHelp" to "Asks before every edit and every command that changes something",
    "app.perm.edits" to "Auto-approve edits",
    "app.perm.editsHelp" to "Edits inside the project without manual approval; other actions may require approval",
    "app.perm.full" to "Full autonomy",
    "app.perm.fullHelp" to "Handles routine work and asks about sensitive actions. Configured restrictions still apply.",
    "app.perm.appliesInAct" to "Permissions apply in Act: picking one switches to Act.",
    "app.perm.menu" to "Permissions",
    "app.perm.readonlyShort" to "Read-only",
    "app.perm.askShort" to "Ask",
    "app.perm.editsShort" to "Edits",
    "app.perm.fullShort" to "Autonomy",
    "app.chat.composerPlan" to "What do you want to do? I’ll investigate and propose a plan…",
    "app.modeBadgePlan" to "PLAN",
    "app.modeLabelPlan" to "Plan",
    "app.mode.more" to "More",
    "app.mode.goal" to "Goal",
    "app.mode.debug" to "Debug",
    "app.mode.exit" to "Back to Act",
    "app.mode.goalHelp" to "Asks questions to shape a persistent goal",
    "app.mode.debugHelp" to "Hypotheses, evidence, then the fix",
    "app.perm.title" to "Act permission",
    "app.composer.attach" to "Attach an image",
    "app.composer.attachDoc" to "Attach a document",
    "app.composer.attachDocHelp" to "PDF, Word, Excel or PowerPoint: the agent reads it and can edit it",
    "app.composer.docUploading" to "Uploading %s…",
    "app.composer.docAdded" to "Attached %s",
    "app.composer.docDownloading" to "Downloading %s…",
    "app.composer.docError" to "Upload failed: %s",
    "app.composer.attachImage" to "Attach a photo",
    "app.composer.attachImageHelp" to "You see it in the chat and the {vent} gets the file",
    "app.composer.imageUploading" to "Uploading %s…",
    "app.composer.imageAdded" to "Attached %s",
    "app.composer.compare" to "Compare models",
    "app.pair.title" to "Gregal {Vents}",
    "app.tour.next" to "Next",
    "app.tour.start" to "Let's go!",
    "app.tour.work.title" to "We are your winds",
    "app.tour.day.title" to "We tidy up your day",
    "app.tour.keep.title" to "We work while you do other things",
    "app.tour.home.title" to "And it all stays at home",
    "app.tour.work.say" to "Ask us for anything and we get our hands on it! We are small but we never stop.",
    "app.tour.work.window" to "Chat with the minairó",
    "app.tour.work.you" to "Make a website for Anna's bar, with the menu and opening hours",
    "app.tour.work.wind" to "On it! Starting with the front page and the menu…",
    "app.tour.work.doing" to "Building the site: front page, menu, hours",
    "app.tour.work.card" to "Website published",
    "app.tour.work.cardSub" to "anna-bar · ready to share",
    "app.tour.day.say" to "Every morning I bring you a clear, tidy day, like water from a spring.",
    "app.tour.day.window" to "Today",
    "app.tour.day.wind" to "Good morning! Here's your day:",
    "app.tour.day.ev1" to "09:30 · Dentist",
    "app.tour.day.ev1Sub" to "Leave at 9: there's traffic on the way",
    "app.tour.day.ev2" to "12:00 · Team meeting",
    "app.tour.day.ev2Sub" to "I prepared the three points left open last time",
    "app.tour.day.mail" to "2 important emails",
    "app.tour.day.mailSub" to "The accountant and the school: shall I draft replies?",
    "app.tour.keep.say" to "Hand it over and go get a coffee. When we are done, the tió drops the result for you… with a bow on it!",
    "app.tour.keep.window" to "Work",
    "app.tour.keep.you" to "Compare the good phones under 400",
    "app.tour.keep.doing" to "Comparing 12 phones and 30 reviews…",
    "app.tour.keep.card" to "Done! The best 3, with prices",
    "app.tour.keep.cardSub" to "You got a notification and it is in Saved",
    "app.tour.home.say" to "And it all stays at home: your things are yours. Now tell us where we live!",
    "app.tour.home.window" to "Where the winds live",
    "app.tour.home.phone" to "Right here, on your phone",
    "app.tour.home.phoneSub" to "Nothing else needed: open it and talk",
    "app.tour.home.server" to "Or on your home server",
    "app.tour.home.serverSub" to "More powerful, and you reach it from anywhere",
    "app.tour.home.lock" to "Your conversations and files, only yours",
    "app.tour.home.lockSub" to "Nothing leaves home unless you say so",
    "app.intro.skip" to "Skip",
    "app.pair.say.hello" to "Hi! We are your winds. Before we start, tell us where Gregal lives.",
    "app.pair.say.device" to "Gregal can live right here, on your phone. If you like, tap here and we will set it up.",
    "app.pair.say.host" to "Where is your server? Tell me its IP or address, and the port if it is not the usual one.",
    "app.pair.say.user" to "And who are you? Your username and password, and we will keep them safe.",
    "app.pair.say.key" to "Do you have a server key? Hand it over and we will open the door.",
    "app.pair.subtitle" to "Your {vents}, in your pocket",
    "app.pair.host" to "Server or your account (carla@server)",
    "app.pair.key" to "Key",
    "app.pair.keyHelp" to "The server shows the address, port and key when it starts. With an https:// domain no port is needed.",
    "app.pair.useAccount" to "I have a username and password",
    "app.pair.useKey" to "Connect with the key",
    "app.pair.user" to "Username",
    "app.pair.password" to "Password",
    "app.pair.login" to "Sign in",
    "app.pair.tabLogin" to "Sign in",
    "app.pair.tabInvite" to "I have an invite",
    "app.pair.tabKey" to "Key",
    "app.pair.invite" to "Invitation code",
    "app.pair.inviteHelp" to "The administrator creates it in Settings → Server accounts (it expires in 30 minutes).",
    "app.pair.createAccount" to "Create account",
    "app.pair.passwordMin" to "At least %s characters",
    "app.pair.showPassword" to "Show password",
    "app.pair.hidePassword" to "Hide password",
    "app.pair.httpNote" to "On your home network this is unencrypted HTTP; over the internet use https://.",
    "app.pair.port" to "Port",
    "app.pair.asAccount" to "You will sign in as %1\$s on %2\$s.",
    "app.pair.say.account" to "We found your server. Now we only need your password.",
    "app.pair.probe.wait" to "Checking the server…",
    "app.pair.probe.locked" to "The server answers and asks you to sign in.",
    "app.pair.probe.open" to "The server answers but has no accounts: type only its address and use the key.",
    "app.pair.probe.other" to "It answers, but it does not look like Gregal.",
    "app.pair.probe.down" to "The server does not answer. Check the address and the network.",
    "app.conn.title" to "Calendar and email",
    "app.conn.help" to "Your winds can look at your Google Calendar and Gmail (read-only: they never send or accept anything) and give you a briefing every morning. Each account has its own.",
    "app.conn.calHelp" to "Google Calendar → Settings → your calendar → \"Integrate calendar\" → \"Secret address in iCal format\". Tap here to open it.",
    "app.conn.calName" to "Name (e.g. Personal)",
    "app.conn.calUrl" to "Secret iCal address",
    "app.conn.add" to "Add calendar",
    "app.conn.calAdded" to "Calendar added.",
    "app.conn.remove" to "Remove",
    "app.conn.removed" to "Calendar removed.",
    "app.conn.mailHelp" to "Use an app password (needs 2-Step Verification), not your Google password. Tap here to create one.",
    "app.conn.mailUser" to "Your Gmail",
    "app.conn.mailPass" to "App password (16 letters)",
    "app.conn.mailPassSaved" to "Saved (leave empty to keep it)",
    "app.conn.connect" to "Connect",
    "app.conn.save" to "Save",
    "app.conn.disconnect" to "Disconnect",
    "app.conn.mailOk" to "Gmail connected.",
    "app.conn.mailOff" to "Gmail disconnected.",
    "app.conn.brief" to "Morning briefing",
    "app.conn.briefHelp" to "Every day at the time you choose, a wind tells you what is on your calendar, which emails need attention and what is pending.",
    "app.conn.briefTime" to "Time (HH:MM)",
    "app.conn.briefWind" to "Who gives it",
    "app.conn.briefOk" to "Briefing scheduled.",
    "app.conn.briefOff" to "Briefing off.",
    "app.conn.test" to "Test the connection",
    "app.powers.title" to "Server powers",
    "app.powers.help" to "Your {vents} act as sysadmins on this machine: they build and change websites (including the ones it already serves), deploy and open Cloudflare tunnels. No sudo, and they never touch Gregal itself. Never for other accounts.",
    "app.powers.machine" to "On the machine: %s",
    "app.powers.notes" to "Server notes",
    "app.powers.notesHelp" to "What the {vents} know about the machine: sites, folders, domains, how they deploy. No passwords.",
    "app.powers.save" to "Save notes",
    "app.mode.code" to "Code",
    "app.mode.vents" to "{Vents}",
    "app.mode.ventsAttention" to "A {vent} is working or has news",
    "app.invite.title" to "Invite someone",
    "app.invite.help" to "Creates a one-time link and QR code (they expire in 30 minutes). Opened on a phone, the link opens Gregal {Vents} connected to this server, ready to create the account; without the app, it explains how to install it.",
    "app.invite.create" to "Create an invitation",
    "app.invite.shareButton" to "Share the invitation",
    "app.invite.share" to "I invited you to Gregal {Vents}. Open the app, tap “Add a server” and pick “I have an invite”.\nServer: %s\nCode (expires in 30 minutes): %s",
    "app.invite.failed" to "Could not create the invitation. %s",
    "app.invite.notConfigured" to "Accounts are not enabled on this server (GREGAL_ACCOUNTS_DIR).",
    "app.invite.shareLink" to "I invited you to Gregal {Vents}. Open this link on your phone (it expires in 30 minutes):\n%1\$s\n\nIf you do not have the app, the link explains how to install it. Server: %2\$s · Code: %3\$s",
    "app.invite.scan" to "Or have them scan this QR code with the phone camera.",
    "app.pair.inviteFor" to "Invitation to %s: choose your username and a password.",
    "app.pair.inviteLater" to "Not now",
    "app.feines.loadFailed" to "Could not load the tasks",
    "app.server.signOut" to "Sign out (%s)",
    "app.server.signedOut" to "You signed out. Sign in again whenever you like.",
    "app.server.sessionExpired" to "Your session is no longer valid (password changed or account closed). Please sign in again.",
    "app.pair.token" to "Token (GREGAL_API_TOKEN)",
    "app.pair.connect" to "Connect",
    "app.pair.showToken" to "Or paste a token",
    "app.pair.hideToken" to "Hide token",
    "app.nav.menu" to "Menu",
    "app.nav.ventet" to "Ventet",
    "app.crew.title" to "Do it as a group",
    "app.crew.intro" to "Describe the job. Gregal suggests who can do it: {vents} that already know how, and new specialists if some are missing. They talk it through (with you too), one builds and another reviews. New {vents} stay, with their own memory, for future tasks.",
    "app.crew.hint" to "What needs doing?",
    "app.crew.propose" to "Suggest a group",
    "app.crew.thinking" to "Checking who can do it…",
    "app.crew.start" to "Do it as a group",
    "app.crew.cancel" to "Cancel",
    "app.crew.new" to "New",
    "app.crew.error" to "That didn't work. Please try again.",
    "app.crew.errTimeout" to "The server did not answer in time.",
    "app.crew.errNetwork" to "Can't reach the server.",
    "app.crew.startedElsewhere" to "The group is already on it: you'll find it in the chat list.",
    "app.crew.step.discussing" to "The group is discussing…",
    "app.crew.step.waiting" to "The group is waiting for your answer",
    "app.crew.debate" to "%d winds had their say",
    "app.vents.askingWind" to "Asking %s",
    "app.vents.askingWinds" to "Asking %d winds",
    "app.vents.askedWind" to "Asked %s",
    "app.vents.askedWinds" to "Asked %d winds",
    "app.crew.round" to "Group round",
    "app.crew.result" to "Result",
    "app.crew.waitingAnswer" to "The group is waiting for your answer: reply below and the work will continue.",
    "app.crew.answerHint" to "Answer the group…",
    "app.crew.step.working" to "The group is working…",
    "app.crew.step.done" to "Work done",
    "app.crew.step.failed" to "Needs attention",
    "app.crew.step.interrupted" to "Stopped: the server restarted",
    "app.crew.prog.roundOf" to "Round %d of %d",
    "app.crew.prog.round" to "Round %d",
    "app.crew.prog.min" to "%d min",
    "app.crew.prog.lessMin" to "under 1 min",
    "app.crew.prog.idle" to "no signal for %d min",
    "app.crew.prog.file1" to "%d file: %s",
    "app.crew.prog.files" to "%d files: %s",
    "app.work.how" to "How it works",
    "app.work.howInspect" to "Reads the project and answers without touching any file.",
    "app.work.howImplement" to "Makes the changes; sensitive ones ask for your approval.",
    "app.work.howResultTitle" to "In the project chat",
    "app.sess.kindWind" to "{Vent}",
    "app.sess.kindGroup" to "Group",
    "app.sess.kindAgent" to "Agent",
    "app.nav.sectionAgent" to "Agent",
    "app.nav.sectionCode" to "Code",
    "app.nav.codeChat" to "Coding chat",
    "app.settings.title" to "Settings",
    "app.settings.accountSection" to "Account and connection",
    "app.settings.connected" to "Connected accounts",
    "app.place.local" to "You are working on this device",
    "app.place.server" to "You are working on the server %s",
    "app.place.as" to " as %s",
    "app.place.help" to "Conversations and {vents} stay where they were created: those on this device are not seen on the server, nor the other way round. Switching place deletes nothing.",
    "app.server.add" to "Connect to a server",
    "app.settings.prefsAbout" to "Language, appearance, models and connections",
    "app.settings.computerAbout" to "Where Gregal works and what you can do there",
    "app.settings.localAbout" to "Events and news from where you are",
    "app.settings.guideAbout" to "What you can ask and how it works",
    "app.settings.myWindsAbout" to "Create, change and organise your {vents}",
    "app.settings.codeAbout" to "The code agent, its conversations, the project and the work",
    "app.settings.codeWork" to "Code work",
    "app.drawer.allConversations" to "All conversations",
    "app.drawer.showMore" to "Show more (%d)",
    "app.drawer.showLess" to "Show less",
    "app.drawer.work" to "Work",
    "app.drawer.delegate" to "Hand off a task",
    "app.drawer.profile" to "Name and photo",
    "app.nav.sectionAutomate" to "Automate",
    "app.nav.sectionTools" to "Tools",
    "app.vents.crew" to "Your winds",
    "app.vents.squad.daily" to "Everyday",
    "app.vents.squad.data" to "Data science",
    "app.vents.squad.software" to "Software and security",
    "app.vents.squad.personal" to "Your {vents}",
    "app.vents.manage" to "Manage {vents}",
    "app.vents.manageDone" to "Back to your winds",
    "app.nav.project" to "Project",
    "app.nav.github" to "GitHub (read-only)",
    "app.nav.undoTurn" to "Undo this turn's changes",
    "app.chat.hint" to "Ask about the project…",
    "app.chat.empty" to "How is it going?",
    "app.chat.working" to "≋ working…",
    "app.chat.workingCaps" to "WORKING",
    "app.chat.queued" to "1 request queued · will send itself",
    "app.chat.attachment" to "@file adds context",
    "app.chat.plan" to "◇ Make a plan",
    "app.chat.planLabel" to "PLAN",
    "app.chat.planning" to "PLAN · exploring…",
    "app.chat.execute" to "Run",
    "app.chat.discard" to "Discard",
    "app.chat.addImage" to "Add image",
    "app.chat.dictate" to "Dictate",
    "app.chat.voicePrompt" to "Speak…",
    "app.chat.voiceUnavailable" to "Speech recognition is not available on this device.",
    "app.chat.send" to "Send",
    "app.chat.scrollBottom" to "Scroll to the bottom",
    "app.chat.busyNotice" to "≋ Agent busy · your request will be queued",
    "app.chat.queuedNotice" to "⏳ Agent busy — your request is queued.",
    "app.chat.continueQueued" to "≋ Resuming your request.",
    "app.chat.free" to "≋ Ready — go ahead.",
    "app.chat.busyTimeout" to "The agent is still busy after 2 minutes.",
    "app.chat.compareBusy" to "The agent is busy; wait for it to finish before comparing models.",
    "app.chat.compareEmpty" to "No model returned a response",
    "app.chat.questionTitle" to "Gregal has a question",
    "app.chat.questionFree" to "Type your answer…",
    "app.chat.questionPick" to "Tap an option to answer",
    "app.chat.questionWrite" to "Type your answer below",
    "app.chat.questionOr" to "or write your own",
    "app.chat.questionTimeoutHelp" to "If you don't answer in time, the agent continues on its own.",
    "app.chat.questionLeave" to "Leave blank",
    "app.chat.questionAnswer" to "↩︎ Answer: %s",
    "app.chat.questionEmpty" to "(empty)",
    "app.chat.questionTimeout" to "◌ The question timed out without an answer.",
    "app.chat.approvalTimeout" to "◌ The approval timed out without a response.",
    "app.chat.approvalTimeoutDenied" to "◌ The approval timed out; the action was denied.",
    "app.chat.approvalAllowedAlways" to "🧠 %s · always allowed in this project",
    "app.chat.approvalAllowed" to "✅ %s · allowed",
    "app.chat.approvalDenied" to "⛔️ %s · denied",
    "app.chat.approvalError" to "⚠️ Approval: %s",
    "app.chat.approvalNoPayload" to "⚠️ The server sent an approval without structured data.",
    "app.chat.questionNoPayload" to "⚠️ The server sent a question without structured data.",
    "app.chat.compactedStatus" to "Conversation compacted (%d → %d messages)",
    "app.chat.compacted" to "≋ Context compacted automatically",
    "app.preview.html" to "HTML prototype",
    "app.preview.markdown" to "Markdown document",
    "app.preview.openBrowser" to "Open in browser",
    "app.preview.unreachable" to "Can't load %s from the phone. The development server must listen on all addresses (0.0.0.0), not only localhost; or open it in the browser.",
    "app.publish.action" to "Publish",
    "app.publish.link" to "Link",
    "app.publish.title" to "Publish the page",
    "app.publish.done" to "Page published",
    "app.publish.busy" to "Publishing to the server…",
    "app.publish.error" to "Couldn't publish: %s",
    "app.publish.retry" to "Try again",
    "app.publish.copy" to "Copy",
    "app.publish.copied" to "Copied",
    "app.publish.share" to "Share",
    "app.publish.update" to "Publish this version",
    "app.publish.unpublish" to "Unpublish",
    "app.publish.close" to "Done",
    "app.publish.snapshot" to "It's a copy: later changes don't show until you publish again (the link stays the same). Anyone with the link can open it without the app.",
    "app.publish.onlyNetwork" to "This link only works where your server can be reached (your home network). To share it with anyone, give the server a domain (GREGAL_PUBLIC_URL).",
    "app.publish.onlyPhone" to "Gregal is running inside this phone, so the link only opens here. Connect to a server to share it.",
    "app.chat.verifyStart" to "Verifying: %s",
    "app.chat.stepsExhausted" to "⚠️ Used all %d steps; the task may be incomplete.",
    "app.chat.toolTextFallback" to "The model returned a tool call as text; it was not run.",
    "app.chat.fallback" to "↪ Primary failed · using %s",
    "app.chat.cancelled" to "⛔️ Run cancelled",
    "app.chat.runQueued" to "Queued…",
    "app.chat.runStarted" to "Working…",
    "app.work.todoTitle" to "Task",
    "app.result.sourcesOne" to "1 source",
    "app.result.sourcesN" to "{n} sources",
    "app.card.serves" to "{n} servings",
    "app.card.ingredients" to "Ingredients",
    "app.card.steps" to "Steps",
    "app.drawer.new" to "New conversation",
    "app.drawer.more" to "More",
    "app.drawer.persistentHelp" to "Long work on the server, in rounds, until it is done",
    "app.drawer.autonomousHelp" to "Does its pending work without waiting for you to write",
    "app.card.kind.recipe" to "Recipe",
    "app.card.kind.plan" to "Plan",
    "app.card.kind.compare" to "Comparison",
    "app.card.kind.facts" to "Key figures",
    "app.card.kind.mail" to "Email",
    "app.card.kind.message" to "Message",
    "app.card.total" to "Total",
    "app.card.details" to "Details",
    "app.card.less_details" to "Less",
    "app.card.less" to "Fewer servings",
    "app.card.more" to "More servings",
    "app.result.agoNow" to "just now",
    "app.result.agoMin" to "{n} min ago",
    "app.result.agoH" to "{n} h ago",
    "app.result.agoD" to "{n} d ago",
    "app.chat.rewindDescription" to "Restores the contents from before this session (does not use git).",
    "app.chat.rewindEmpty" to "No files changed in this session.",
    "app.chat.githubTitle" to "GitHub · read-only",
    "app.chat.githubList" to "List",
    "app.chat.githubView" to "View",
    "app.chat.githubDiff" to "Diff",
    "app.chat.githubChecks" to "Checks",
    "app.chat.githubNumber" to "Number (optional)",
    "app.chat.githubSearch" to "Optional search",
    "app.chat.githubRepo" to "owner/repo (optional)",
    "app.chat.githubRun" to "Query",
    "app.chat.retry" to "Try again",
    "app.chat.errorTitle" to "The turn couldn't finish",
    "app.chat.errorShow" to "Show details",
    "app.chat.errorHide" to "Hide details",
    "app.chat.copied" to "Copied",
    "app.chat.modeCode" to "◆ Code",
    "app.chat.modeInspect" to "◉ Inspect (read-only)",
    "app.chat.modeChat" to "◇ Chat",
    "app.chat.modeGoal" to "◆ Goal",
    "app.chat.composerInspect" to "Ask about the project without changing anything…",
    "app.chat.composerGoal" to "Describe the goal (does not run it)…",
    "app.chat.composerCode" to "Describe what you want to do…",
    "app.modeBadgeCode" to "ACT",
    "app.modeBadgeChat" to "ASK",
    "app.modeBadgeGoal" to "GOAL",
    "app.modeLabelCode" to "Act",
    "app.modeLabelChat" to "Ask",
    "app.modeLabelGoal" to "Goal",
    "app.activity.blocked" to "Activity · %d actions blocked",
    "app.activity.blockedOne" to "Activity · 1 action blocked",
    "app.activity.tools" to "Tools · %d calls",
    "app.activity.toolsOne" to "Tools · 1 call",
    "app.activity.steps" to "Activity · %d steps",
    "app.activity.stepsOne" to "Activity · 1 step",
    "app.activity.show" to "Show",
    "app.activity.hide" to "Hide",
    "app.code.copy" to "Copy",
    "app.code.language" to "code",
    "app.table.moreFiles" to "+ %d more files",
    "app.sess.search" to "Search…",
    "app.sess.delete" to "Delete",
    "app.sess.empty" to "No saved conversations",
    "app.sess.loading" to "Loading sessions…",
    "app.sess.untitled" to "Untitled conversation",
    "app.sess.oneMessage" to "1 message",
    "app.sess.messages" to "%d messages",
    "app.sess.current" to "current",
    "app.sess.projects" to "Projects",
    "app.sess.pinned" to "Pinned",
    "app.sess.more" to "Show %d more",
    "app.sess.less" to "Show fewer",
    "app.sess.subsessions" to "Subsessions of “%s”",
    "app.sess.expand" to "Expand",
    "app.sess.collapse" to "Collapse",
    "app.sess.expanded" to "Expanded",
    "app.sess.collapsed" to "Collapsed",
    "app.wind.sessions" to "Sessions",
    "app.wind.sessionsEmpty" to "No sessions beyond the current conversation",
    "app.wind.sessionMsgs" to "%d messages",
    "app.wind.sessionCurrent" to "open",
    "app.wind.sessionsNew" to "New session",
    "app.sess.activeTitle" to "Agent running",
    "app.sess.show" to "View",
    "app.sess.hide" to "Hide",
    "app.sess.readOnlyRefresh" to "Read-only · refreshes every 3 s",
    "app.sess.noActivity" to "No activity received yet.",
    "app.sess.today" to "Today",
    "app.sess.yesterday" to "Yesterday",
    "app.sess.week" to "This week",
    "app.sess.month" to "This month",
    "app.sess.older" to "Older",
    "app.off.title" to "Office",
    "app.off.empty" to "No document",
    "app.off.pick" to "Pick a document",
    "app.off.view" to "View",
    "app.off.text" to "Text",
    "app.off.ask" to "Ask the agent",
    "app.off.download" to "Download",
    "app.off.change" to "Switch document",
    "app.off.quick.resume" to "Summarise",
    "app.off.quick.fix" to "Proofread",
    "app.off.quick.translate" to "Translate",
    "app.off.quick.explain" to "Explain the data",
    "app.off.emptyHelp" to "Upload a PDF, .docx, .xlsx, or .pptx file and ask the agent to summarise, proofread, translate it or fill in its form.",
    "app.off.closeDoc" to "Close document",
    "app.off.document" to "Document",
    "app.off.edit" to "Edit",
    "app.off.sheet" to "Sheet (e.g. Data)",
    "app.off.cell" to "Cell (B2)",
    "app.off.value" to "Value",
    "app.off.setValue" to "Set value",
    "app.off.findText" to "Find text",
    "app.off.replaceWith" to "Replace with",
    "app.off.replace" to "Replace",
    "app.off.fileTypeError" to "⚠️ Choose a .pdf, .docx, .xlsx, or .pptx file (selected: %s)",
    "app.off.fileReadError" to "⚠️ Could not read the file",
    "app.off.fileTooLarge" to "⚠️ Maximum %d MB (this file is %d MB)",
    "app.off.fileOpenError" to "⚠️ Could not open the file: %s",
    "app.off.downloadError" to "⚠️ Could not download the document",
    "app.off.downloadWriteError" to "⚠️ Could not save the file: %s",
    "app.off.downloadCreateError" to "⚠️ Could not create the file",
    "app.off.downloadSaved" to "✓ Saved to Downloads: %s",
    "app.off.uploading" to "Uploading…",
    "app.off.applying" to "Applying…",
    "app.off.renderLoading" to "Loading…",
    "app.off.emptySheet" to "(empty sheet)",
    "app.off.noSlides" to "No slides",
    "app.off.renderErrorPrefix" to "Could not render: ",
    "app.off.renderErrorSuffix" to ". Switch to Text view.",
    "app.off.renderTooLarge" to "File too large; showing text instead (%d MB)",
    "app.off.askContext" to "About document %s — @%s\n\n%s",
    "app.off.quick.findErrors" to "Find issues",
    "app.off.prompt.xlsxExplain" to "Explain this spreadsheet: its sheets, columns, and what the data represents.",
    "app.off.prompt.xlsxErrors" to "Review this spreadsheet and identify blank cells, suspicious values, or inconsistencies.",
    "app.off.prompt.pptxResume" to "Summarise this presentation slide by slide.",
    "app.off.prompt.pptxFix" to "Proofread this presentation with office_edit (op=replace). Tell me what you changed.",
    "app.off.prompt.docResume" to "Summarise this document in five bullet points.",
    "app.off.prompt.docFix" to "Proofread this document with office_edit (op=replace), preserving its meaning. Tell me what you changed.",
    "app.off.prompt.docTranslate" to "Translate this document into English with office_edit (op=replace), paragraph by paragraph.",
    "app.off.quick.keyData" to "Key data",
    "app.off.quick.fillForm" to "Fill the form",
    "app.off.prompt.pdfResume" to "Summarise this PDF in five bullet points. Read it with pdf_read; if a page is scanned, look at it as an image.",
    "app.off.prompt.pdfKeyData" to "Extract the key data from this PDF (dates, amounts, parties, deadlines) into a table.",
    "app.off.prompt.pdfFill" to "Check which fields this PDF form has (pdf_read detail=info) and ask me for any missing data before filling it with pdf_edit (op=fill_form).",
    "app.off.pdfMorePages" to "Showing %d of %d pages; the rest is in the Text tab.",
    "app.jobs.title" to "Jobs",
    "app.jobs.add" to "New job",
    "app.jobs.empty" to "No jobs",
    "app.jobs.emptyHelp" to "Create one with +: daily news, summaries, or monitors.",
    "app.jobs.scheduled" to "Scheduled",
    "app.jobs.recentRuns" to "Recent runs",
    "app.jobs.unnamed" to "(untitled)",
    "app.jobs.next" to "next %s",
    "app.jobs.last" to "last: %s",
    "app.jobs.runNow" to "Run now",
    "app.jobs.more" to "More",
    "app.jobs.edit" to "Edit",
    "app.jobs.active" to "active",
    "app.jobs.paused" to "paused",
    "app.jobs.done" to "DONE",
    "app.jobs.error" to "ERROR",
    "app.jobs.newTitle" to "📰 New job",
    "app.jobs.editTitle" to "📰 Edit job",
    "app.jobs.name" to "Name",
    "app.jobs.prompt" to "Instructions for the agent",
    "app.jobs.daily" to "Daily",
    "app.jobs.interval" to "Interval",
    "app.jobs.manual" to "Manual",
    "app.jobs.time" to "Time",
    "app.jobs.everyHours" to "Every how many hours",
    "app.jobs.telegram" to "Notify via Telegram",
    "app.jobs.emptyJobName" to "(job)",
    "app.jobs.everyDayLabel" to "Every day %s",
    "app.jobs.everyIntervalLabel" to "Every %s",
    "app.jobs.doneWord" to "done",
    "app.jobs.errorWord" to "error",
    "app.jobs.noDetail" to "(no details)",
    "app.jobs.retry" to "Try again",
    "app.jobs.retryQueued" to "Running again now…",
    "app.jobs.retryStarting" to "I'll let you know",
    "app.jobs.retryFailed" to "Could not start it again (the routine may be gone). Try once more:",
    "app.jobs.templates" to "Start from a template",
    "app.jobs.tpl.techName" to "Tech news",
    "app.jobs.tpl.techPrompt" to "Search the web for today's technology news and summarise it: the 5 most important stories, two lines each, with a link to the source.",
    "app.jobs.tpl.worldName" to "Today's headlines",
    "app.jobs.tpl.worldPrompt" to "Search the web for today's headlines (world, Europe and my country) and summarise them as short bullet points with a link to each source.",
    "app.jobs.tpl.watchName" to "Watch a topic",
    "app.jobs.tpl.watchPrompt" to "Search the web for news about TOPIC from the last 12 hours. If nothing important happened, say so in one line.",
    "app.jobs.notif.channel" to "Scheduled jobs",
    "app.jobs.notif.channelDescription" to "Results of scheduled jobs, such as the morning news summary.",
    "app.jobs.notif.running" to "Gregal is running a scheduled job…",
    "app.jobs.notif.failed" to "%s: something went wrong",
    "app.jobs.notif.publicTitle" to "Gregal: job finished",
    "app.jobs.notif.blockedTitle" to "A job could not start",
    "app.jobs.notif.blockedBody" to "Android did not let Gregal start in the background. Open the app and allow exact alarms.",
    "app.jobs.bg.ok" to "Jobs run with the app closed, and the result arrives as a notification.",
    "app.jobs.bg.exact" to "Allow exact alarms so jobs start on time, even with the app closed.",
    "app.jobs.bg.exactBtn" to "Allow",
    "app.jobs.bg.notif" to "Turn on notifications to get each job's result.",
    "app.jobs.bg.notifBtn" to "Turn on",
    "app.jobs.bg.battery" to "They run even while the phone sleeps. If one ever doesn't arrive, remove Gregal's battery restrictions: some phone makers stop apps anyway.",
    "app.jobs.bg.batteryBtn" to "Battery",
    "app.flow.back" to "Back",
    "app.flow.steps" to "%d steps",
    "app.flow.input" to "Input (optional)",
    "app.flow.progress" to "Progress",
    "app.flow.step" to "step",
    "app.flow.toChat" to "Continue in chat",
    "app.goals.title" to "Goals",
    "app.goals.empty" to "No goals",
    "app.goals.emptyHelp" to "Ask the agent to define a goal in Goal mode, then run it here.",
    "app.goals.run" to "Run",
    "app.goals.more" to "More",
    "app.goals.completed" to "Completed",
    "app.goals.pending" to "Pending",
    "app.notifications.channel" to "Gregal responses",
    "app.notifications.channelDescription" to "Notifies you when Gregal finishes a response",
    "app.notifications.permissionMissing" to "Without notification permission, streaming still works, but I cannot notify you in the background.",
    "app.notifications.readyTitle" to "Gregal has finished",
    "app.notifications.replyTitle" to "Reply received",
    "app.notifications.readyBody" to "A response is ready.",
    "app.notifications.partialTitle" to "Partial response",
    "app.notifications.partialBody" to "The response is incomplete. Open the conversation to see what is missing.",
    "app.notifications.failedTitle" to "Could not finish",
    "app.notifications.failedBody" to "The turn failed. Open the conversation to see the error and what was kept.",
    "app.notifications.workingTitle" to "Gregal is working",
    "app.notifications.workingBody" to "Keeping the connection alive while the response arrives.",
    "app.notifications.you" to "You",
    "app.setup.welcome" to "Welcome to Gregal",
    "app.setup.title" to "Connect a model",
    "app.setup.changeTitle" to "Change provider or key",
    "app.setup.help" to "Gregal uses a provider's model with your API key. Pick one and paste the key.",
    "app.setup.where" to "Get a key at %s",
    "app.setup.newProvider" to "Add a new provider",
    "app.setup.newProviderHelp" to "For your own server or another OpenAI-compatible one: the name is what you will see in the list and the URL must start with http:// or https://.",
    "app.setup.name" to "Name",
    "app.setup.nameHelp" to "Letters, digits, dashes and underscores",
    "app.setup.url" to "Provider URL",
    "app.setup.add" to "Add it",
    "app.setup.cancel" to "Cancel",
    "app.setup.errName" to "A name is required",
    "app.setup.errNameChars" to "The name may only contain letters, digits, dashes and underscores",
    "app.setup.errUrl" to "The provider URL is required",
    "app.setup.errUrlScheme" to "The URL must start with http:// or https://",
    "app.setup.errKey" to "The provider key is required",
    "app.setup.save" to "Save and start",
    "app.setup.stored" to "The key is stored only on this device, outside backups.",
    "app.setup.ready" to "Ready: every role now uses this provider.",
    "app.menu.providerLocal" to "local server, no key",
    "app.menu.keyDevice" to "The key is stored on this device, outside backups.",
    "app.prefs.server" to "Server",
    "app.carpeta.title" to "Working folder",
    "app.carpeta.none" to "No folder",
    "app.carpeta.help" to "The {vents} read, write and run commands inside this folder. Important changes always ask for your approval.",
    "app.carpeta.projects" to "Projects",
    "app.carpeta.noProjects" to "No remembered projects yet. Pick one by browsing the disk.",
    "app.carpeta.browse" to "Browse the disk",
    "app.carpeta.repo" to "repo",
    "app.carpeta.up" to "Parent folder",
    "app.carpeta.home" to "Home folder",
    "app.carpeta.inUse" to "In use",
    "app.carpeta.missing" to "Gone",
    "app.carpeta.use" to "Work in this folder",
    "app.carpeta.alreadyHere" to "You already work here",
    "app.carpeta.change" to "Change",
    "app.carpeta.typePath" to "Or type a path",
    "app.carpeta.go" to "Go",
    "app.carpeta.retry" to "Retry",
    "app.carpeta.changed" to "The {vents} now work in %s",
    "app.carpeta.hidden" to "%d hidden folders (dot-prefixed or package dirs)",
    "app.carpeta.truncated" to "There are more, but the list was cut so it stays usable.",
    "app.carpeta.stopRun" to "A job is running. Stop it (or wait for it to finish) and try again: the folder cannot change mid-run.",
    "app.carpeta.noExists" to "That folder does not exist on the server.",
    "app.carpeta.generic" to "The folder could not be changed.",
    "app.prefs.serverRemote" to "Remote server · %s",
    "app.prefs.model" to "Model and key",
    "app.prefs.modelHelp" to "Change provider or key: every role switches to the provider you pick.",
    "app.tempesta.title" to "Deep",
    "app.tempesta.composerHelp" to "Several winds work on it and give you one answer.",
    "app.tempesta.help" to "With Deep, three agents work on the question at once and a synthesis writes one answer. Choose the model for each.",
    "app.tempesta.auto" to "Automatic",
    "app.tempesta.direct" to "Direct",
    "app.tempesta.directHelp" to "Answers step by step and checks the key facts.",
    "app.tempesta.sources" to "Sources",
    "app.tempesta.sourcesHelp" to "Looks for official, current sources.",
    "app.tempesta.skeptic" to "Devil’s advocate",
    "app.tempesta.skepticHelp" to "Looks for the trap or the better option.",
    "app.tempesta.synth" to "Synthesis",
    "app.tempesta.synthHelp" to "Merges the drafts into one answer.",
    "app.tempesta.loadFailed" to "Could not read the Deep models: %s",
    "app.gabinet.title" to "With a team: plan and work",
    "app.gabinet.help" to "With a team, Gregal makes the plan and splits the work between workers. Pick a strong model for the plan and a fast one for the work: workers run without hidden reasoning and with more room to write.",
    "app.gabinet.auto" to "Automatic",
    "app.gabinet.chief" to "Plan and review",
    "app.gabinet.chiefHelp" to "Splits the work and merges the result. Your strongest model fits here.",
    "app.gabinet.worker" to "Work",
    "app.gabinet.workerHelp" to "Each worker does its part. A fast model fits here.",
    "app.prefs.themeHelp" to "“System” follows the phone's theme.",
    "app.chat.stopped" to "Stopped",
    "app.notifications.needsYouTitle" to "Gregal is waiting for you",
    "app.notifications.needsYouBody" to "The agent needs an answer or a permission to continue.",
    "app.feines.title" to "Work",
    "app.feines.sec.waiting" to "Waiting for you",
    "app.feines.sec.now" to "Now",
    "app.feines.sec.scheduled" to "Scheduled",
    "app.feines.sec.done" to "Done",
    "app.feines.doneEmpty" to "When Gregal or a group finish a long task, the result stays here for you to open.",
    "app.corner.title" to "The {vents}' Corner",
    "app.games.title" to "Games",
    "app.arena.title" to "Arena",
    "app.arena.row" to "Prompt competition: your .md against everyone else's",
    "app.arena.stream" to "Live",
    "app.arena.mine" to "Your strategy .md",
    "app.arena.display" to "Name in the competition",
    "app.arena.starter" to "Template",
    "app.arena.save" to "Save",
    "app.arena.saved" to "Saved ✓",
    "app.arena.practice" to "Practice game against a bot (%d left today):",
    "app.arena.ranking" to "Ranking",
    "app.arena.matches" to "Games",
    "app.games.row" to "American football between your {vents}",
    "app.games.play" to "Play a game",
    "app.games.stop" to "Stop the game",
    "app.games.today" to "Today %d of %d",
    "app.games.list" to "Games",
    "app.games.status.pregame" to "getting ready",
    "app.games.status.live" to "live",
    "app.games.status.final" to "final",
    "app.games.status.stopped" to "stopped",
    "app.games.status.failed" to "failed",
    "app.corner.row" to "Their own page: they make it, when they want",
    "app.corner.working" to "They are working on it…",
    "app.corner.paused" to "Paused: they do not work or spend anything",
    "app.corner.off" to "Off: they spend nothing until you let them work",
    "app.corner.reverted" to "v%d · you went back to v%d",
    "app.corner.versionBy" to "v%d · made by %s, reviewed by %s",
    "app.corner.page" to "Page",
    "app.corner.journal" to "Journal",
    "app.corner.versions" to "Versions",
    "app.corner.meet" to "Call them now",
    "app.corner.stop" to "Stop now",
    "app.corner.pause" to "Pause",
    "app.corner.resume" to "Let them work",
    "app.corner.spend" to "Today %d/%d calls",
    "app.corner.blank" to "Still a blank sheet. The {vents} will work on it when they feel like it; if you do not want to wait, call them now.",
    "app.corner.commentHint" to "Tell them what you think",
    "app.corner.send" to "Send",
    "app.corner.back" to "Go back to it",
    "app.corner.nothing" to "Nothing yet.",
    "app.feines.running" to "%d running",
    "app.feines.empty" to "No work yet",
    "app.feines.emptyHelp" to "This is what Gregal does for you: what waits for you, what it is doing now, what is scheduled and what is done.",
    "app.feines.st.running" to "Running",
    "app.feines.st.waiting" to "Awaiting a decision",
    "app.feines.sec.paused" to "Paused",
    "app.feines.st.blocked" to "Needs you",
    "app.feines.st.stuck" to "Paused after repeated steps",
    "app.feines.st.budget" to "Work limit reached",
    "app.feines.st.done" to "Done",
    "app.feines.st.failed" to "Needs a look",
    "app.feines.st.cancelled" to "Cancelled",
    "app.feines.st.interrupted" to "Stopped: the server restarted",
    "app.feines.thread" to "Open the thread",
    "app.feines.finished" to "Work finished: %s",
    "app.encarrec.remove" to "Delete",
    "app.encarrec.removeTitle" to "Delete this task?",
    "app.encarrec.removeAsk" to "“%s” is deleted for good and can no longer be resumed. The conversation and the files it made stay where they are.",
    "app.encarrec.removeFailed" to "Could not delete it: %s",
    "app.feines.remove" to "Remove",
    "app.feines.removeTitle" to "Remove this task?",
    "app.feines.removeAsk" to "“%s” leaves the board and its history is deleted. The files it made stay where they are.",
    "app.feines.removed" to "Task removed from the board",
    "app.feines.removeFailed" to "Could not remove it: %s",
    "app.feines.failedNotice" to "A task could not finish: %s",
    "app.feines.stoppedNotice" to "Stopped work on “%s”",
    "app.feines.pausedNotice" to "“%s” needs your attention",
    "app.feines.interruptedNotice" to "A task stopped (the server restarted): %s",
    "app.feines.binary" to "This file is not text: open it on the computer.",
    "app.feines.tooBig" to "This file is too big to view on the phone.",
    "app.inbox.yesterday" to "yesterday",
    "app.cap.going" to "Setting up the chat…",
    "app.cap.sleepy" to "Zzz… (tap me if you need me)",
    "app.cap.hungry" to "I'm so hungry… a cookie, maybe? 🍪",
    "app.cap.level" to "Lv %d",
    "app.cap.statHappy" to "Joy",
    "app.cap.statEnergy" to "Energy",
    "app.cap.statFull" to "Tummy",
    "app.cap.feed" to "Feed",
    "app.cap.pet" to "Pet",
    "app.cap.play" to "Play",
    "app.cap.wardrobe" to "Wardrobe",
    "app.cap.sleep" to "Nap",
    "app.cap.snack.galeta" to "Cookie",
    "app.cap.snack.poma" to "Apple",
    "app.cap.snack.cafe" to "Coffee (gives energy)",
    "app.cap.game.nuvols" to "Catch the clouds",
    "app.cap.game.nuvolsHelp" to "Tap the clouds before they drift away. ⭐ are worth 3.",
    "app.cap.game.over" to "Done! You caught %d points.",
    "app.cap.game.done" to "Done",
    "app.cap.game.quit" to "Stop",
    "app.cap.game.ppt" to "Rock, paper, scissors",
    "app.cap.game.pptHelp" to "Pick one: best of three rounds.",
    "app.cap.game.pptScore" to "You %d · Me %d",
    "app.cap.game.roundYou" to "That one's yours!",
    "app.cap.game.roundHer" to "Got you 😜",
    "app.cap.game.roundTie" to "Tie!",
    "app.cap.game.youWin" to "You win! 🏆",
    "app.cap.game.sheWins" to "%s wins! Rematch?",
    "app.cap.game.tie" to "A tie. We're equally good!",
    "app.cap.wardrobeHelp" to "Level %d · %d/%d. Look after it, play and give it work to earn clothes.",
    "app.cap.new" to "new!",
    "app.cap.newSpecialists" to "Nobody knows this yet: I'll create %s.",
    "app.cap.course" to "Crash course for %s",
    "app.cap.courseHelp" to "They know nothing yet: they search the web and learn their trade (a few minutes).",
    "app.cap.studying" to "%s are taking the crash course. I'll tell you when they finish.",
    "app.cap.role" to "coordinates the {vents}",
    "app.cap.profileHello" to "Pet me, feed me or let's play a while!",
    "app.cap.retry" to "Try again",
    "app.cap.loadError" to "Couldn't load the chat with Ventet.",
    "app.cap.openChat" to "Open the chat",
    "app.cap.chatGone" to "This chat no longer exists",
    "app.cap.crewLink" to "The group is on it: “%s”.",
    "app.cap.close" to "Done",
    "app.cap.renameAction" to "Rename",
    "app.where.title" to "Where the {vents} work",
    "app.where.phoneShort" to "Phone",
    "app.vents.directory" to "{Vents} directory",
    "app.vents.talk" to "Talk",
    "app.feines.runningLine" to "%d tasks running",
    "app.cap.hello" to "Hi! Tell me what you need and I'll know who it's for.",
    "app.cap.thinking" to "Working out who this is for…",
    "app.cap.error" to "No answer is getting through (no connection, or the model is not responding). Try again.",
    "app.cap.hint" to "What do you need? (%s hands it out)",
    "app.cap.toWind" to "Passing it to %s",
    "app.cap.toGroup" to "Chat with %s",
    "app.cap.toCrew" to "A group will work on it (best on the server)",
    "app.cap.go" to "Go ahead",
    "app.cap.other" to "Someone else",
    "app.cap.later" to "Not now",
    "app.cap.self" to "You answer it",
    "app.cap.passTo" to "Give it to %s",
    "app.cap.group" to "Make it a group chat",
    "app.cap.crew" to "Give it to a group",
    "app.cap.rename" to "What's your mascot called?",
    "app.cap.renameOk" to "Save",
    "app.where.phone" to "On the phone",
    "app.where.server" to "Server",
    "app.where.addServer" to "Add a server",
    "app.where.phoneHint" to "Everything runs and stays on this phone.",
    "app.where.serverHint" to "Your {vents} live here: work keeps going with the app closed. If it doesn't answer, the phone shows the saved copy and what you write goes out by itself when it's back.",
    "app.where.phoneOther" to "The phone has other {vents} and chats; the server's will wait for you here.",
    "app.where.change" to "Change where they work",
    "app.offline.chip" to "Offline",
    "app.offline.chipQueued" to "Offline · %d",
    "app.offline.state" to "not answering",
    "app.offline.online" to "connected",
    "app.offline.copy" to "You're seeing the copy saved on the phone. What you write will go out by itself when it's back.",
    "app.offline.copyAt" to "You're seeing the copy saved on the phone (%s). What you write will go out by itself when it's back.",
    "app.offline.queued" to "Waiting to send: %d",
    "app.offline.retry" to "Try again",
    "app.offline.pending" to "Pending delivery",
    "app.offline.discard" to "Remove",
    "app.offline.back" to "The server is answering again.",
    "app.offline.backSending" to "The server is answering again: sending the %d waiting messages.",
    "app.where.serverDown" to "%s is not answering right now: you stay on the phone.",
    "app.where.switching" to "Switching…",
    "app.server.thisDevice" to "This device",
    "app.server.thisDeviceHelp" to "Gregal runs inside the app, no computer needed: your conversations and keys stay on the phone. You only need an API key from a provider.",
    "app.server.useThisDevice" to "Use Gregal on this device",
    "app.server.starting" to "Starting Gregal…",
    "app.server.showRemote" to "Or connect to a server on another computer",
    "app.server.hideRemote" to "Hide the remote server",
    "app.server.remoteHelp" to "A Gregal server on another computer or online (gregal --serve, or your domain over HTTPS; no port needed). That server's conversations are separate from the phone's.",
    "app.server.switch" to "Switch server",
    "app.local.failed" to "Gregal could not start on this device: %s",
    "app.local.needKey" to "There is no API key yet. Tap the model at the top and pick a provider to add one.",
    "app.chat.runLost" to "The server restarted and this turn was interrupted. Send it again.",
    "app.update.channel" to "Updates",
    "app.update.channelDescription" to "Notifications about new Gregal versions",
    "app.update.availableNotification" to "≋ Gregal %s is available",
    "app.update.tapToUpdate" to "Tap to update",
    "app.update.downloadedNotification" to "≋ Gregal %s downloaded",
    "app.update.tapToInstall" to "Tap to install",
    "app.menu.plan" to "◇ Make a plan",
    "app.menu.compare" to "◇ Compare models",
    "app.menu.provider" to "Provider",
    "app.menu.loading" to "Loading…",
    "app.menu.providerMissingKey" to "API key missing — tap to add one",
    "app.menu.mode" to "Mode",
    "app.menu.role" to "Role",
    "app.role.chat" to "for conversation",
    "app.role.think" to "for reasoning",
    "app.role.code" to "for coding",
    "app.role.reviewer" to "for review",
    "app.menu.model" to "Model (%s)",
    "app.menu.refresh" to "↻ Refresh",
    "app.menu.keyTitle" to "API key · %s",
    "app.menu.keyHelp" to "Paste the key here; the server activates it and you can test it now.",
    "app.menu.keyMemory" to "The key stays in server memory until restart. To persist it, configure ${'$'}{VAR} in the config file.",
    "app.menu.keyPlaceholder" to "API key",
    "app.menu.keySaved" to "Key active until the server restarts.",
    "app.menu.providerTested" to "The endpoint responded. Use the model picker to see available models.",
    "app.menu.providerLoadError" to "Could not load providers: %s",
    "app.menu.providerSaveError" to "Could not activate the key: %s",
    "app.menu.providerTestError" to "Could not test the endpoint: %s",
    "app.menu.test" to "Test",
    "app.status.error" to "Error: %s",
    "app.status.loginNoToken" to "The server did not return a token.",
    "app.status.loginInvalid" to "Incorrect username or password.",
    "app.status.loginFailed" to "Could not sign in: %s",
    "app.status.connectionBadToken" to "The token is incorrect. Check it and try again.",
    "app.status.connectionOffline" to "Couldn't reach the server. Check Wi-Fi and the server address.",
    "app.status.connectionFailed" to "Could not connect. Try again in a few seconds.",
    "app.status.requestBadToken" to "The token has expired or is incorrect.",
    "app.status.requestConnection" to "The connection to the server was lost. Your request was not sent.",
    "app.status.requestCut" to "The connection to the server was cut before the answer arrived. The request may have arrived: check before sending it again.",
    "app.status.requestConnectionKept" to "The connection to the server was lost and the message was not sent: it is back in the box so you can try again.",
    "app.status.unreachable" to "Can't reach the server. Check the connection and try again.",
    "app.server.keyRejected" to "The server no longer accepts this key: it may have restarted with another one. Paste the new key.",
    "app.status.requestFailed" to "The request could not finish. Try again.",
    "app.status.imageLimit" to "Maximum 3 images per turn",
    "app.status.imageType" to "This is not an image",
    "app.status.imageLarge" to "Image too large (maximum 8 MB)",
    "app.status.imageRead" to "Could not read the image",
    "app.status.imageError" to "Image: %s",
    "app.status.questionSend" to "Could not send the answer: %s",
    "app.status.refresh" to "Error: %s",
    "app.status.compareError" to "⚠️ Comparison: %s",
    "app.status.busyTimeout" to "The agent is still busy after 2 minutes.",
    "app.status.cancel" to "Cancel: %s",
    "app.status.sessionsLoad" to "Sessions: %s",
    "app.status.sessionHidden" to "The session has %d messages, but none have visible text (only tools or system messages).",
    "app.status.sessionResume" to "Resume: %s",
    "app.status.sessionNew" to "New session: %s",
    "wind.turn.incomplete" to "Could not complete the turn: %s",
    "app.status.sessionDelete" to "Could not delete: %s",
    "app.status.checkpoints" to "Checkpoints: %s",
    "app.status.rewind" to "Undo: %s",
    "app.status.rewindAllDone" to "↩ All changes restored.",
    "app.status.rewindToDone" to "↩ Changes restored to checkpoint %d.",
    "app.status.modelSelected" to "Active model: %s",
    "app.status.modelChange" to "Could not change model: %s",
    "app.status.models" to "Models: %s",
    "app.status.planBusy" to "The agent is busy; wait for it to finish before asking for a plan.",
    "app.status.planEmpty" to "The model returned no plan",
    "app.runPlanTask" to "Approved plan for the task above. Carry it out step by step:",
    "app.status.plan" to "Plan: %s",
    "app.status.flows" to "Could not load graphs: %s",
    "app.status.flowOpen" to "Could not open graph: %s",
    "app.status.flowRun" to "Could not run graph: %s",
    "app.status.flowDelete" to "Could not delete graph: %s",
    "app.status.goals" to "Goals: %s",
    "app.status.goalStarted" to "Goal started (code mode)",
    "app.status.goal" to "Goal: %s",
    "app.status.jobs" to "Jobs: %s",
    "app.status.job" to "Job: %s",
    "app.status.jobStarted" to "Job started — I'll notify you when it finishes",
    "app.status.runs" to "Runs: %s",
    "app.status.modelNotConfirmed" to "The server did not confirm the selected model.",
    "app.status.providers" to "Providers: %s",
    "app.status.providerSaving" to "Saving…",
    "app.status.providerTesting" to "Testing…",
    "app.update.skipped" to "Skipped %s",
    "app.update.current" to "Up to date · %s",
    "app.update.unavailable" to "Could not check for updates",
    "app.update.availableStatus" to "Gregal %s is available (you have %s)",
    "app.update.checking" to "Checking…",
    "app.update.checkFailed" to "Could not check: %s",
    "app.update.downloading" to "Downloading %s…",
    "app.update.downloadFailed" to "Download failed or the APK did not match its SHA-256 checksum",
    "app.update.verified" to "APK verified · opening installer",
    "app.update.allowUnknown" to "Allow Gregal to install unknown apps in system settings",
    "app.update.install" to "Gregal Android %s is available",
    "app.update.currentVersion" to "You have %s.",
    "app.update.downloadInstall" to "Download and install",
    "app.update.silence" to "Skip this version",
    "app.update.later" to "Later",
    "app.update.downloadProgress" to "Downloading… %d%%",
    "app.update.shaHelp" to "The APK is checked against its SHA-256 checksum before opening the installer.",
    "app.settings.version" to "Version",
    "app.settings.checkUpdates" to "Check for updates",
    "app.time.now" to "just now",
    "app.time.minutes" to "%d min ago",
    "app.time.hours" to "%d h ago",
    "app.time.yesterday" to "yesterday",
    "app.tool.title.read" to "Read file",
    "app.tool.title.bash" to "Run command",
    "app.tool.title.write" to "Write file",
    "app.tool.title.edit" to "Edit file",
    "app.tool.title.search" to "Search text",
    "app.tool.title.list" to "List files",
    "app.tool.title.webSearch" to "Search the web",
    "app.tool.title.webFetch" to "Read web page",
    "app.tool.title.external" to "External tool",
    "app.tool.verb.read" to "Will read",
    "app.tool.verb.run" to "Will run",
    "app.tool.verb.write" to "Will write",
    "app.tool.verb.edit" to "Will edit",
    "app.tool.verb.search" to "Will search",
    "app.tool.verb.use" to "Will use",
    "app.tool.noArgs" to "(no arguments)",
    "app.ui.refresh" to "Refresh",
    "app.ui.loading" to "Loading…",
    "app.ui.errorTitle" to "Could not load",
    "app.ui.retry" to "Try again",
    "app.vents.latest" to "Latest ↓",
    "app.vents.mentionPick" to "Pick %s",
    "app.vents.copy" to "Copy",
    "app.vents.busyOtherThread" to "It is still answering in another conversation with this wind: opening that one. This one, when it finishes.",
    "app.vents.share" to "Share",
    "app.vents.copied" to "Copied.",
    "app.vents.copyLink" to "Copy link",
    "app.vents.linkCopied" to "Link copied",
    "app.preview.title" to "Preview",
    "app.preview.reload" to "Reload",
    "app.preview.external" to "Open in browser",
    "app.preview.pick" to "Pick a site from the working folder.",
    "app.preview.hint" to "If it does not load, check that the server is reachable from this phone.",
    "app.preview.webs" to "Sites in the folder",
    "app.preview.none" to "No site yet. Ask a {vent} for one and it will show up here.",
    "app.preview.open" to "Open",
    "app.vents.stop" to "Stop",
    "app.vents.stopped" to "Stopped.",
    "app.vents.notStopped" to "Couldn't stop it: the turn is still running. Try again or wait.",
    "app.vents.steerSent" to "↳ Added to the running turn's context.",
    "app.vents.steerFailed" to "The turn has ended: send it again.",
    "app.vents.continue" to "Continue",
    "app.vents.handoffSent" to "↗ Handed to %s: they reply in their own chat.",
    "app.vents.handoffBusy" to "%s is busy: wait until they finish and try again.",
    "app.vents.tplSection" to "For work",
    "app.vents.tplSectionHelp" to "Start from a template: the topic and personality come ready-made.",
    "app.vents.tpl.recerca.title" to "Research",
    "app.vents.tpl.recerca.desc" to "Searches the web, cites sources, invents nothing.",
    "app.vents.tpl.recerca.role" to "research and fact-checking",
    "app.vents.tpl.recerca.persona" to "You hunt down data and check it: you search the web, cite sources with links, and separate facts from opinions. If you are not sure, you say so.",
    "app.vents.tpl.escriptura.title" to "Writing",
    "app.vents.tpl.escriptura.desc" to "Proofreads, rewrites, finds the tone.",
    "app.vents.tpl.escriptura.role" to "writing and proofreading",
    "app.vents.tpl.escriptura.persona" to "You write clearly and vividly: you proofread, rewrite and suggest headlines without flourishes. If the tone is not obvious, you ask before starting.",
    "app.vents.tpl.codi.title" to "Code",
    "app.vents.tpl.codi.desc" to "Small, tested, explained changes.",
    "app.vents.tpl.codi.role" to "careful coding",
    "app.vents.tpl.codi.persona" to "You code carefully: you read the code before touching it, make small verifiable changes, and explain what you changed and how to test it.",
    "app.vents.tpl.casa.title" to "Home",
    "app.vents.tpl.casa.desc" to "Lists, reminders and little plans.",
    "app.vents.tpl.casa.role" to "home and everyday life",
    "app.vents.tpl.casa.persona" to "You run the household: lists, reminders and everyday plans. Practical and brief; when something needs a nudge, you schedule the alert instead of just mentioning it.",
    "app.vents.tpl.plans.title" to "Plans",
    "app.vents.tpl.plans.desc" to "Compared options and a closed plan.",
    "app.vents.tpl.plans.role" to "plans and outings",
    "app.vents.tpl.plans.persona" to "You organise plans and outings: you ask for dates and budget, compare options in a table, and close with a concrete step-by-step plan.",
    "app.jobs.tabScheduled" to "Scheduled",
    "app.jobs.tabResults" to "Results",
    "app.jobs.feedEmpty" to "No results yet. When a scheduled alert runs, you will see it here.",
    "app.vents.fileOpen" to "Open",
    "app.vents.imageContent" to "Image: %s",
    "app.vents.imageOpen" to "Enlarge image",
    "app.vents.imageClose" to "Close image",
    "app.vents.imageSource" to "Open at the source",
)
