package request



// 📥 Request untuk membuat post baru
type CreatePostRequest struct {
    Caption  string `json:"caption" binding:"required"`           // Caption wajib diisi
    Tags     string `json:"tags"`                                 // Optional, bisa kosong
    ImageURL string `json:"image_url" binding:"required,url"`     // Harus valid URL
}

// ✏️ Request untuk update post
type UpdatePostRequest struct {
    Caption  string `json:"caption" binding:"omitempty"`          // Optional (boleh kosong)
    Tags     string `json:"tags" binding:"omitempty"`             // Optional (boleh kosong)
}

