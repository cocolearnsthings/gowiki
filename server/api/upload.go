package api

import (
	"encoding/json"
	"net/http"
)

type UploadRequest struct {
	Filename     string
	Size         int64
	ContentType  string
	Continuation string
}

// we bunde the return of presigned URLs for multipart upload with the initial request.
//
// Alternatively, we could have a separate endpoint to get the presigned URLs
// that has the following advantages:
//   - handling large videos better if the upload time exceeds the time the presigned URLs are valid for.
//     This tradeoff can be calculated by checking the average upload speed of videos
//     and the size of the videos being uploaded. Then if calculating the trade off using the following equation:
//     (<video_size> / <part_size> ) * <upload_time_per_part> > <presigned_url_validity_time>
//   - if client doesn't estimate file size accurately (eg. due to encoding wrappers or other overheads)
//   - very large files where the number of parts is very high make it not practical to return all presigned URLs
//   - client side network issues can mean that some parts need re-uploading or re-getting presigned URLs
//
// Let's keep it simple to start with though!
type UploadResponse struct {
	UploadId     string
	Key          string // S3 object key
	Parts        []UploadPart
	Continuation string // Continuation token if more parts are needed
}

type UploadPart struct {
	PartNumber int
	Url        string
	Size       int64
}

// todo:
// read and understand TestContainers / LocalStack for testing S3 locally
// implement local S3 testing
func (a *ApiServer) uploadHandler(w http.ResponseWriter, r *http.Request) {
	req := &UploadRequest{}
	reqErr := ParsePostRequest(r, req)
	if reqErr != nil {
		http.Error(w, reqErr.Error(), http.StatusBadRequest)
		return
	}

	if req.Filename == "" || req.Size <= 0 || req.ContentType == "" {
		http.Error(w, "missing required fields", http.StatusBadRequest)
		return
	}

	data := map[string]string{
		"Filename":     req.Filename,
		"ContentType":  req.ContentType,
		"Continuation": req.Continuation,
	}
	json.NewEncoder(w).Encode(data)
}

// Completion APis to implement later
type CompleteUploadRequest struct {
	UploadId string
	Etags    map[int]string // map of part number to ETag
}

type CompleteUploadResponse struct {
	Success bool
	Message string
}
