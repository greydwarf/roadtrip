# Roadtrip

The Roadtrip context helps a small group of people traveling together plan music for their trip.

## Language

**Trip**:
A road journey that a group plans to take together, represented in Roadtrip by a name. It must have at least two **Participants** to be finalized. The **Trip creator** may cancel it before finalization; a canceled trip is read-only until the creator deletes it.

**Participant**:
A person signed in with Google who takes part in a **Trip** and plans its music. Participation is specific to a Trip; the person may participate in multiple Trips.

**Trip creator**:
The **Participant** who creates a **Trip**, manages its invitation, removes **Participants**, and finalizes or cancels the **Trip**. The creator cannot leave an active trip, and cannot cancel a finalized trip.

**Invitation**:
The means by which a traveler joins a **Trip**. Its creator can close it to prevent new **Participants** from joining and reopen it while the Trip remains editable.

**Song suggestion**:
A song selected from Spotify's catalog and paired with a playable YouTube video URL by a **Participant** for the **Trip playlist**. Each Spotify track can have one suggestion; selecting an existing suggestion casts that participant's **Vote** for it. Its **Song owner** may replace its YouTube URL before finalization. The owner confirms the selected video after seeing its title and channel.

**Song owner**:
The **Participant** responsible for a **Song suggestion**'s YouTube video URL. Initially the original suggester; if that Participant leaves or is removed, ownership passes to one remaining Participant who has ever voted for the song, even if that Vote is no longer active. If no remaining Participant has ever voted for it, the Song suggestion is removed from the Trip's potential playlist.

**Vote**:
A **Participant**'s support for a song to be included in the **Trip playlist**. Suggesting or selecting an existing song casts one vote for that participant. Each participant may hold one vote per song and may change or remove votes before the playlist is finalized. Removing a vote does not remove the song suggestion, and the fact that the participant voted remains relevant to earned veto slots and song ownership while they remain a participant in the Trip. When someone leaves or is removed and later rejoins, their earlier vote history no longer counts. A song qualifies when it has votes from more than half of the Trip's Participants and has no active Veto.

**Veto**:
A **Participant**'s choice to block a song from the **Trip playlist**; a participant earns one veto slot for every five distinct songs they have ever voted for, even if they later remove a vote. A veto blocks the song for everyone, including the participant's own vote. Only one participant can hold an active veto on a song at a time, and its owner may change its target before the playlist is finalized.

**Trip playlist**:
The collection of songs the group plans to listen to during a **Trip**. It contains all songs that meet the vote threshold, in random order chosen once at finalization, and is created as an unlisted YouTube playlist in the **Trip creator**'s account. Its title is the trip name. The **Trip creator** can finalize only when at least one song qualifies and all qualifying songs have been added successfully; until then the trip stays editable and can be retried. After finalization, all **Participants** can see the YouTube playlist link.
