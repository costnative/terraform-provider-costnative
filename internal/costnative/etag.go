package costnative

// IfMatch applies a write only while the resource still has etag, the ETag of an earlier read or
// write; otherwise the API answers 412 and changes nothing (IsPreconditionFailed). A write with an
// empty etag, as an object read from a list has, and an operation that takes no condition are refused
// before they are sent, because the write would apply whatever the version.
func IfMatch(etag string) RequestOption {
	return func(o *requestOptions) { o.ifMatch = &etag }
}

// versioned is a resource that keeps the ETag of the response that carried it. A list carries no
// versions, so a resource read from one has none.
type versioned interface {
	setETag(etag string)
}
