package postgres

import (
	"testing"

	"telesrv/internal/domain"
	"telesrv/internal/store/postgres/sqlcgen"
)

func testCollectibleEmojiBytes(t *testing.T) (int64, *int64, []byte) {
	t.Helper()
	value := testCollectibleEmojiStatusValue()
	raw, id, err := encodeEmojiStatusCollectible(value)
	if err != nil {
		t.Fatalf("encode collectible emoji status: %v", err)
	}
	if id == nil {
		t.Fatal("collectible emoji status encoded without id")
	}
	return value.DocumentID, id, raw
}

func assertCollectibleUsers(t *testing.T, label string, users []domain.User, want domain.EmojiStatusCollectible) {
	t.Helper()
	for _, user := range users {
		if user.EmojiStatusCollectible != want {
			t.Fatalf("%s user %d collectible emoji status = %+v, want %+v", label, user.ID, user.EmojiStatusCollectible, want)
		}
	}
}

func TestDialogPeerUserPreservesCollectibleEmojiStatus(t *testing.T) {
	docID, id, raw := testCollectibleEmojiBytes(t)
	want := testCollectibleEmojiStatusValue()
	user := dialogPeerUser(501, 77, "", "Alice", "", "", "", true, false, false, 0, 0,
		docID, int64(want.Until), id, raw, 0, false, false)
	if user.EmojiStatusCollectible != want.Collectible {
		t.Fatalf("dialog peer collectible emoji status = %+v, want %+v", user.EmojiStatusCollectible, want.Collectible)
	}
}

func TestMessageRowsPreserveCollectibleEmojiStatus(t *testing.T) {
	docID, id, raw := testCollectibleEmojiBytes(t)
	want := testCollectibleEmojiStatusValue()

	list := domain.MessageList{}
	appendUserFromMessageRow(&list, map[int64]struct{}{}, sqlcgen.ListMessagesByUserRow{
		PeerUserID:                       501,
		PeerEmojiStatusDocumentID:        docID,
		PeerEmojiStatusUntil:             int64(want.Until),
		PeerEmojiStatusCollectibleID:     id,
		PeerEmojiStatusCollectible:       raw,
		FromUserUserID:                   502,
		FromUserEmojiStatusDocumentID:    docID,
		FromUserEmojiStatusUntil:         int64(want.Until),
		FromUserEmojiStatusCollectibleID: id,
		FromUserEmojiStatusCollectible:   raw,
	})
	if len(list.Users) != 2 {
		t.Fatalf("message row users = %d, want 2", len(list.Users))
	}
	assertCollectibleUsers(t, "message row", list.Users, want.Collectible)

	backward := sqlcgen.ListMessagesBackwardRow{
		PeerUserID:                       503,
		PeerEmojiStatusDocumentID:        docID,
		PeerEmojiStatusUntil:             int64(want.Until),
		PeerEmojiStatusCollectibleID:     id,
		PeerEmojiStatusCollectible:       raw,
		FromUserUserID:                   504,
		FromUserEmojiStatusDocumentID:    docID,
		FromUserEmojiStatusUntil:         int64(want.Until),
		FromUserEmojiStatusCollectibleID: id,
		FromUserEmojiStatusCollectible:   raw,
	}
	backwardList := domain.MessageList{}
	appendUserFromMessageRow(&backwardList, map[int64]struct{}{}, backwardRowToByUserRow(backward))
	if len(backwardList.Users) != 2 {
		t.Fatalf("backward row users = %d, want 2", len(backwardList.Users))
	}
	assertCollectibleUsers(t, "backward row", backwardList.Users, want.Collectible)

	byIDList := domain.MessageList{}
	appendUsersFromMessageIDRow(&byIDList, map[int64]struct{}{}, sqlcgen.GetMessageBoxesByIDsRow{
		PeerUserID:                       505,
		PeerEmojiStatusDocumentID:        docID,
		PeerEmojiStatusUntil:             int64(want.Until),
		PeerEmojiStatusCollectibleID:     id,
		PeerEmojiStatusCollectible:       raw,
		FromUserUserID:                   506,
		FromUserEmojiStatusDocumentID:    docID,
		FromUserEmojiStatusUntil:         int64(want.Until),
		FromUserEmojiStatusCollectibleID: id,
		FromUserEmojiStatusCollectible:   raw,
	})
	if len(byIDList.Users) != 2 {
		t.Fatalf("by-id row users = %d, want 2", len(byIDList.Users))
	}
	assertCollectibleUsers(t, "by-id row", byIDList.Users, want.Collectible)
}

func TestUpdateEventRowsPreserveCollectibleEmojiStatus(t *testing.T) {
	docID, id, raw := testCollectibleEmojiBytes(t)
	want := testCollectibleEmojiStatusValue()

	after := usersFromUpdateEventRow(sqlcgen.ListUserUpdateEventsAfterRow{
		PeerUserID:                        501,
		PeerEmojiStatusDocumentID:         docID,
		PeerEmojiStatusUntil:              int64(want.Until),
		PeerEmojiStatusCollectibleID:      id,
		PeerEmojiStatusCollectible:        raw,
		FromUserUserID:                    502,
		FromUserEmojiStatusDocumentID:     docID,
		FromUserEmojiStatusUntil:          int64(want.Until),
		FromUserEmojiStatusCollectibleID:  id,
		FromUserEmojiStatusCollectible:    raw,
		FwdUserID:                         503,
		FwdUserEmojiStatusDocumentID:      docID,
		FwdUserEmojiStatusUntil:           int64(want.Until),
		FwdUserEmojiStatusCollectibleID:   id,
		FwdUserEmojiStatusCollectible:     raw,
		ReplyUserID:                       504,
		ReplyUserEmojiStatusDocumentID:    docID,
		ReplyUserEmojiStatusUntil:         int64(want.Until),
		ReplyUserEmojiStatusCollectibleID: id,
		ReplyUserEmojiStatusCollectible:   raw,
	})
	if len(after) != 4 {
		t.Fatalf("update event users = %d, want 4", len(after))
	}
	assertCollectibleUsers(t, "update event", after, want.Collectible)

	batch := usersFromBatchDispatchRow(sqlcgen.BatchListDispatchEventsRow{
		PeerUserID:                        501,
		PeerEmojiStatusDocumentID:         docID,
		PeerEmojiStatusUntil:              int64(want.Until),
		PeerEmojiStatusCollectibleID:      id,
		PeerEmojiStatusCollectible:        raw,
		FromUserUserID:                    502,
		FromUserEmojiStatusDocumentID:     docID,
		FromUserEmojiStatusUntil:          int64(want.Until),
		FromUserEmojiStatusCollectibleID:  id,
		FromUserEmojiStatusCollectible:    raw,
		FwdUserID:                         503,
		FwdUserEmojiStatusDocumentID:      docID,
		FwdUserEmojiStatusUntil:           int64(want.Until),
		FwdUserEmojiStatusCollectibleID:   id,
		FwdUserEmojiStatusCollectible:     raw,
		ReplyUserID:                       504,
		ReplyUserEmojiStatusDocumentID:    docID,
		ReplyUserEmojiStatusUntil:         int64(want.Until),
		ReplyUserEmojiStatusCollectibleID: id,
		ReplyUserEmojiStatusCollectible:   raw,
	})
	if len(batch) != 4 {
		t.Fatalf("batch dispatch users = %d, want 4", len(batch))
	}
	assertCollectibleUsers(t, "batch dispatch", batch, want.Collectible)
}
