package constant

// Labels ARE THE MESSAGES THE CLIENT GETS FOR ONE KIND OF TAXONOMY ROW
type Labels struct {
	Invalid  string
	NotFound string
	Taken    string
	InUse    string
}

var (
	ArtistLabels = Labels{
		Invalid:  "Data artis tidak valid.",
		NotFound: "Artis tidak ditemukan.",
		Taken:    "Slug sudah dipakai artis lain.",
		InUse:    "Artis masih dipakai lagu. Lepas dari lagu dulu sebelum menghapus.",
	}
	SourceLabels = Labels{
		Invalid:  "Data sumber tidak valid.",
		NotFound: "Sumber tidak ditemukan.",
		Taken:    "Slug sudah dipakai sumber lain.",
		InUse:    "Sumber masih dipakai lagu. Lepas dari lagu dulu sebelum menghapus.",
	}
	TagLabels = Labels{
		Invalid:  "Data tag tidak valid.",
		NotFound: "Tag tidak ditemukan.",
		Taken:    "Slug sudah dipakai tag lain.",
		InUse:    "Tag masih dipakai konten. Lepas dari konten dulu sebelum menghapus.",
	}
)
