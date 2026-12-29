package constant

const (
	MsgInternalError    = "Terjadi kesalahan di server."
	MsgServerInitFailed = "Server gagal dijalankan."
	MsgRouteNotFound    = "Endpoint tidak ditemukan."
	MsgMethodNotAllowed = "Method tidak didukung untuk endpoint ini."
	MsgSongInvalid      = "Data lagu tidak valid."
	MsgLyricsInvalid    = "Lirik tidak valid."
	MsgSlugTakenClient  = "Slug sudah dipakai lagu lain."
	MsgSlugLockedClient = "Slug tidak bisa diubah karena lagu pernah dipublikasikan."
	MsgSlugTaken        = "slug sudah dipakai"
	MsgSlugLocked       = "slug terkunci setelah lagu pernah dipublikasikan"
	MsgSongNotFound     = "Lagu tidak ditemukan."
	MsgSongPublished    = "lagu masih published"

	MsgPostNotFound = "Tulisan tidak ditemukan."
	MsgPostInvalid  = "Data tulisan tidak valid."

	MsgSlugTakenPostClient = "Slug sudah dipakai tulisan lain."

	MsgPostSlugLocked       = "slug terkunci setelah tulisan pernah dipublikasikan"
	MsgPostPublished        = "tulisan masih published"
	MsgSlugLockedPostClient = "Slug tidak bisa diubah karena tulisan pernah dipublikasikan."
	MsgPostPublishedClient  = "Tulisan masih published. Ubah ke draft dulu sebelum menghapus."

	MsgLiteratureNotFound = "Sastra tidak ditemukan."
	MsgLiteratureInvalid  = "Data sastra tidak valid."

	MsgSlugTakenLiteratureClient = "Slug sudah dipakai sastra lain."

	MsgLiteratureSlugLocked       = "slug terkunci setelah sastra pernah dipublikasikan"
	MsgLiteraturePublished        = "sastra masih published"
	MsgSlugLockedLiteratureClient = "Slug tidak bisa diubah karena sastra pernah dipublikasikan."
	MsgLiteraturePublishedClient  = "Sastra masih published. Ubah ke draft dulu sebelum menghapus."

	MsgFootnoteIDInvalid    = "id catatan kaki harus bilangan bulat positif"
	MsgFootnoteIDDuplicate  = "id catatan kaki sudah dipakai catatan lain"
	MsgFootnoteTextRequired = "teks catatan kaki wajib diisi"

	MsgSongPublishedClient = "Lagu masih published. Ubah ke draft dulu sebelum menghapus."

	MsgRelationsInvalid = "Relasi lagu tidak valid."
	MsgRelationUnknown  = "Ada artist, sumber, atau tag yang tidak ditemukan."
	MsgRelationNotFound = "relasi tidak ditemukan"

	MsgTagsInvalid      = "Tag tidak valid."
	MsgTagUnknown       = "tag tidak ditemukan"
	MsgTagUnknownClient = "Ada tag yang tidak ditemukan."

	MsgSettingsInvalid  = "Pengaturan situs tidak valid."
	MsgSettingKeyFormat = "key hanya huruf kecil, angka, dan garis bawah"

	MsgUploadInvalid     = "Data upload tidak valid."
	MsgUploadKindInvalid = "harus song, literature, atau post"
	MsgUploadTypeInvalid = "harus image/jpeg, image/png, atau image/webp"
	MsgUploadSizeFmt     = "harus antara 1 dan %d byte"
	MsgStorageDisabled   = "Upload gambar belum diaktifkan di server."

	MsgTaxonomyNotFound = "data tidak ditemukan"
	MsgTaxonomyInUse    = "data masih dipakai"

	MsgSourceKindInvalid = "harus anime, game, album, atau lainnya"

	MsgFieldRequired    = "wajib diisi"
	MsgCoverURLStorage  = "harus berupa URL gambar yang diunggah lewat /api/admin/uploads"
	MsgSlugFormat       = "hanya huruf kecil, angka, dan tanda hubung (contoh: izayoi-lionheart)"
	MsgInvalidStatus    = "harus draft atau published"
	MsgYearRangeFmt     = "harus antara %d dan %d"
	MsgMustBeJSONObject = "harus berupa objek JSON"
	MsgMaxLenFmt        = "maksimal %d karakter"
	MsgMaxItemsFmt      = "maksimal %d item"
	MsgIDDuplicate      = "id tidak boleh berulang"

	MsgSchemaVersionRequired = "schemaVersion wajib diisi"
	MsgSpanMin               = "span minimal 1"
	MsgSpanMismatchFmt       = "total span %d tidak sama dengan jumlah baris %d"
	MsgRubyUnbalanced        = "kurung ruby { } tidak seimbang"
	MsgFootnoteMissingFmt    = "penanda [^%d] dipakai tapi tidak ada di footnotes"
	MsgFootnoteUnusedFmt     = "catatan kaki %d ada di footnotes tapi tidak dipakai"

	MsgQueryInvalid      = "Parameter query tidak valid."
	MsgLimitInvalidFmt   = "harus berupa angka bulat antara 1 dan %d"
	MsgLatestTypeInvalid = "harus all, song, literature, atau post"
	MsgCursorInvalid     = "cursor tidak valid"
	MsgIDInvalid         = "harus berupa angka bulat positif"

	MsgBodyEmpty        = "body request kosong"
	MsgBodyTooLargeFmt  = "body request melebihi %d byte"
	MsgBodyInvalidJSON  = "JSON tidak valid: %w"
	MsgBodySingleObject = "body request hanya boleh berisi satu objek JSON"

	MsgDatabaseURLRequired    = "config: DATABASE_URL wajib diisi"
	MsgDatabaseURLInvalid     = "server: DATABASE_URL tidak bisa dibaca"
	MsgJWTSecretRequired      = "config: JWT_SECRET wajib diisi minimal %d karakter"
	MsgJWTTTLInvalid          = "config: JWT_TTL harus durasi positif, contoh 24h"
	MsgCookieSecureInvalid    = "config: COOKIE_SECURE harus true atau false"
	MsgR2Incomplete           = "config: R2_ACCOUNT_ID, R2_ACCESS_KEY_ID, R2_SECRET_ACCESS_KEY, R2_BUCKET dan R2_PUBLIC_BASE_URL harus diisi semua atau dikosongkan semua"
	MsgR2PublicBaseURLInvalid = "config: R2_PUBLIC_BASE_URL harus URL http(s) lengkap, contoh https://cdn.example.com"
	MsgPoolCreateFailed       = "server: gagal membuat pool database: %w"
	MsgMailDriverInvalid      = "config: MAIL_DRIVER harus console, resend, atau dikosongkan"
	MsgMailIncomplete         = "config: MAIL_DRIVER=resend butuh RESEND_API_KEY, MAIL_FROM dan CMS_URL"
	MsgCMSURLInvalid          = "config: CMS_URL harus URL http(s) lengkap, contoh https://cms.example.com"
)

const (
	MsgAdminEmailInvalid     = "Email admin tidak valid."
	MsgAdminEmailTaken       = "Email admin sudah terdaftar."
	MsgAdminPasswordTooShort = "Password minimal 12 karakter."
	MsgAdminPasswordTooLong  = "Password maksimal 72 byte."
)

const (
	MsgLoginInvalid       = "Email atau password salah."
	MsgLoginTooMany       = "Terlalu banyak percobaan login. Coba lagi nanti."
	MsgLoginRequestFailed = "Data login tidak valid."
	MsgEmailTooLong       = "Email maksimal 254 karakter."
	MsgPasswordTooLong    = "Password maksimal 72 byte."
	MsgNotLoggedIn        = "Silakan login terlebih dahulu."
)

const (
	MsgEmailInvalid        = "email tidak valid"
	MsgForgotRequestFailed = "Data lupa password tidak valid."
	MsgResetRequestFailed  = "Data reset password tidak valid."
	MsgResetLinkInvalid    = "Link reset tidak valid atau sudah kedaluwarsa."
	MsgMailDisabled        = "Pengiriman email belum diaktifkan di server."
	MailResetSubject       = "Reset password CMS Nerine Japonica"
	MailResetTextFmt       = "Ada permintaan reset password untuk akun CMS Nerine Japonica kamu.\n\nBuka link ini dalam %d menit untuk membuat password baru:\n\n%s\n\nKalau bukan kamu yang meminta, abaikan email ini. Password kamu tidak berubah."
)
