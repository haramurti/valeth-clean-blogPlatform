package domain

// GridCell adalah isi satu kotak di grid "tentang gua" sisi kiri blog
type GridCell struct {
	Image string `json:"image,omitempty"`
	Text  string `json:"text,omitempty"`
}

// GridSlot adalah kotak yang siap ditampilin, lengkap sama labelnya
type GridSlot struct {
	Key, Label string
	GridCell
}

// GridCenter adalah kotak besar di tengah, isinya foto pemilik blog
const GridCenter = "me"

// Urutannya dari kiri atas, baris demi baris. CSS yang naruh kotak tengah.
var gridSlots = []GridSlot{
	{Key: "mbti", Label: "mbti"}, {Key: "food", Label: "food"}, {Key: "character", Label: "character"}, {Key: "color", Label: "color"},
	{Key: "place", Label: "place"}, {Key: "season", Label: "season"},
	{Key: "hobby", Label: "hobby"}, {Key: "music", Label: "music"},
	{Key: "career", Label: "career path"}, {Key: "flower", Label: "flower"}, {Key: "animal", Label: "animal"}, {Key: "app", Label: "fav app or game"},
	{Key: GridCenter, Label: "foto lu"},
}

func IsGridKey(key string) bool {
	for _, s := range gridSlots {
		if s.Key == key {
			return true
		}
	}
	return false
}

// GridSlots pakai foto profil di tengah kalau belum ada foto khusus
func (u User) GridSlots() []GridSlot {
	slots := make([]GridSlot, len(gridSlots))
	for i, s := range gridSlots {
		s.GridCell = u.Grid[s.Key]
		if s.Key == GridCenter && s.Image == "" {
			s.Image = u.Avatar
		}
		slots[i] = s
	}
	return slots
}
