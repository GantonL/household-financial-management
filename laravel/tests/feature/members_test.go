package feature_test

import (
	"net/url"
	"testing"

	"app/tests"
)

// Test requests default to a foreign host, which the app rejects.
const base = "http://127.0.0.1:8000"

func TestMembersCanBeAddedEditedSearchedAndDeleted(t *testing.T) {
	client := tests.New(t)

	client.Post(base+"/members", url.Values{"name": {"Dana"}}).AssertInertia("Members")
	client.Post(base+"/members", url.Values{"name": {"Yoav"}}).AssertInertia("Members")
	client.Put(base+"/members/1", url.Values{"name": {"Dana L"}}).AssertInertia("Members")

	client.Get(base+"/members?sort=name&dir=desc").AssertInertia("Members").
		AssertPropCount("members", 2).AssertProp("members.0.name", "Yoav")
	client.Get(base+"/members?q=dana").AssertPropCount("members", 1)

	client.Delete(base + "/members/1").AssertInertia("Members")
	client.Get(base+"/members").AssertPropCount("members", 1)
	client.Delete(base + "/members/1").AssertNotFound()
}

func TestMemberNameIsRequired(t *testing.T) {
	client := tests.New(t)

	client.Post(base+"/members", url.Values{"name": {""}}).AssertInvalidMessage("name", "השדה תיאור הוא חובה.")
	client.Get(base+"/members").AssertPropCount("members", 0)
}

func TestForeignHostsAreRejected(t *testing.T) {
	tests.New(t).Get("http://evil.example/members").AssertForbidden()
}
