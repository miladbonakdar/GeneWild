package worldstore

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/miladbonakdar/GeneWild/internal/sim"
)

const DefaultDirectory = "data/worlds"

var (
	ErrAlreadyExists = errors.New("world already exists")
	ErrInvalidID     = errors.New("invalid world id")
	ErrNotFound      = errors.New("world not found")
)

type Store struct {
	dir string
}

func New(dir string) *Store {
	if strings.TrimSpace(dir) == "" {
		dir = DefaultDirectory
	}
	return &Store{dir: dir}
}

func (s *Store) Directory() string {
	return s.dir
}

func (s *Store) List() ([]sim.WorldSummary, error) {
	if err := s.ensureDirectory(); err != nil {
		return nil, err
	}

	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return nil, err
	}

	worlds := make([]sim.WorldSummary, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}

		summary, err := readSummary(filepath.Join(s.dir, entry.Name()))
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", entry.Name(), err)
		}
		worlds = append(worlds, summary)
	}

	sort.Slice(worlds, func(i int, j int) bool {
		return worlds[i].CreatedAt > worlds[j].CreatedAt
	})

	return worlds, nil
}

func (s *Store) Create(options sim.WorldGenerationOptions) (sim.WorldSummary, error) {
	if err := s.ensureDirectory(); err != nil {
		return sim.WorldSummary{}, err
	}

	createdAt := options.CreatedAt.UTC()
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	}
	options.CreatedAt = createdAt
	if options.Seed == 0 {
		options.Seed = createdAt.UnixNano()
	}
	if strings.TrimSpace(options.Name) == "" {
		options.Name = fmt.Sprintf("World %s", createdAt.Format("2006-01-02 15:04:05"))
	}
	if strings.TrimSpace(options.ID) == "" {
		options.ID = s.uniqueID(slugify(options.Name), createdAt)
	} else {
		id, err := cleanID(options.ID)
		if err != nil {
			return sim.WorldSummary{}, err
		}
		options.ID = id
	}

	document := sim.GenerateWorldDocument(options)
	if err := s.Save(document); err != nil {
		return sim.WorldSummary{}, err
	}

	return document.Summary(), nil
}

func (s *Store) Save(document sim.WorldDocument) error {
	if err := s.ensureDirectory(); err != nil {
		return err
	}
	if err := sim.ValidateWorldDocument(document); err != nil {
		return err
	}

	id, err := cleanID(document.ID)
	if err != nil {
		return err
	}
	path := s.pathForID(id)
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("%w: %s", ErrAlreadyExists, id)
	} else if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}

	tempPath := path + ".tmp"
	file, err := os.OpenFile(tempPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}

	encoder := json.NewEncoder(file)
	encoder.SetEscapeHTML(false)
	encodeErr := encoder.Encode(document)
	closeErr := file.Close()
	if encodeErr != nil {
		_ = os.Remove(tempPath)
		return encodeErr
	}
	if closeErr != nil {
		_ = os.Remove(tempPath)
		return closeErr
	}

	return os.Rename(tempPath, path)
}

func (s *Store) Load(id string) (sim.WorldDocument, error) {
	id, err := cleanID(id)
	if err != nil {
		return sim.WorldDocument{}, err
	}

	file, err := os.Open(s.pathForID(id))
	if errors.Is(err, os.ErrNotExist) {
		return sim.WorldDocument{}, fmt.Errorf("%w: %s", ErrNotFound, id)
	}
	if err != nil {
		return sim.WorldDocument{}, err
	}
	defer file.Close()

	var document sim.WorldDocument
	if err := json.NewDecoder(file).Decode(&document); err != nil {
		return sim.WorldDocument{}, err
	}
	if err := sim.ValidateWorldDocument(document); err != nil {
		return sim.WorldDocument{}, err
	}

	return document, nil
}

func (s *Store) Delete(id string) error {
	id, err := cleanID(id)
	if err != nil {
		return err
	}

	if err := os.Remove(s.pathForID(id)); errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("%w: %s", ErrNotFound, id)
	} else if err != nil {
		return err
	}

	return nil
}

func (s *Store) ensureDirectory() error {
	return os.MkdirAll(s.dir, 0o755)
}

func (s *Store) uniqueID(base string, createdAt time.Time) string {
	if base == "" {
		base = "world"
	}

	prefix := fmt.Sprintf("%s-%s", base, createdAt.Format("20060102-150405"))
	id := prefix
	for suffix := 2; ; suffix++ {
		if _, err := os.Stat(s.pathForID(id)); errors.Is(err, os.ErrNotExist) {
			return id
		}
		id = fmt.Sprintf("%s-%d", prefix, suffix)
	}
}

func (s *Store) pathForID(id string) string {
	return filepath.Join(s.dir, id+".json")
}

func readSummary(path string) (sim.WorldSummary, error) {
	file, err := os.Open(path)
	if err != nil {
		return sim.WorldSummary{}, err
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	token, err := decoder.Token()
	if err != nil {
		return sim.WorldSummary{}, err
	}
	if delimiter, ok := token.(json.Delim); !ok || delimiter != '{' {
		return sim.WorldSummary{}, fmt.Errorf("world document must be a JSON object")
	}

	var version int
	var id string
	var name string
	var seed int64
	var createdAt string
	var info sim.WorldInfo
	var preview sim.MinimapSnapshot
	for decoder.More() {
		token, err := decoder.Token()
		if err != nil {
			return sim.WorldSummary{}, err
		}
		key, ok := token.(string)
		if !ok {
			return sim.WorldSummary{}, fmt.Errorf("world document key is not a string")
		}

		switch key {
		case "version":
			if err := decoder.Decode(&version); err != nil {
				return sim.WorldSummary{}, err
			}
		case "id":
			if err := decoder.Decode(&id); err != nil {
				return sim.WorldSummary{}, err
			}
		case "name":
			if err := decoder.Decode(&name); err != nil {
				return sim.WorldSummary{}, err
			}
		case "seed":
			if err := decoder.Decode(&seed); err != nil {
				return sim.WorldSummary{}, err
			}
		case "createdAt":
			if err := decoder.Decode(&createdAt); err != nil {
				return sim.WorldSummary{}, err
			}
		case "world":
			if err := decoder.Decode(&info); err != nil {
				return sim.WorldSummary{}, err
			}
		case "preview":
			if err := decoder.Decode(&preview); err != nil {
				return sim.WorldSummary{}, err
			}
		case "tiles":
			return summaryFromHeader(version, id, name, seed, createdAt, info, preview, path)
		default:
			var ignored json.RawMessage
			if err := decoder.Decode(&ignored); err != nil {
				return sim.WorldSummary{}, err
			}
		}
	}

	return summaryFromHeader(version, id, name, seed, createdAt, info, preview, path)
}

func summaryFromHeader(
	version int,
	id string,
	name string,
	seed int64,
	createdAt string,
	info sim.WorldInfo,
	preview sim.MinimapSnapshot,
	path string,
) (sim.WorldSummary, error) {
	if version != sim.WorldDocumentVersion {
		return sim.WorldSummary{}, fmt.Errorf("unsupported world document version %d", version)
	}
	if info.ID == "" {
		info.ID = id
	}
	if info.Name == "" {
		info.Name = name
	}
	if info.Seed == 0 {
		info.Seed = seed
	}
	if info.CreatedAt == "" {
		info.CreatedAt = createdAt
	}
	if info.ID == "" {
		info.ID = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	}
	if info.Columns <= 0 || info.Rows <= 0 || info.TileSize <= 0 {
		return sim.WorldSummary{}, fmt.Errorf("world metadata has invalid dimensions")
	}
	if preview.Width > 0 && preview.World.Columns == 0 {
		preview.World = info
	}
	if preview.Width > 0 && len(preview.Legend) == 0 {
		preview.Legend = sim.TileLegend()
	}

	return sim.WorldSummary{
		ID:        info.ID,
		Name:      info.Name,
		Seed:      info.Seed,
		CreatedAt: info.CreatedAt,
		World:     info,
		TileCount: info.Columns * info.Rows,
		Preview:   preview,
	}, nil
}

func cleanID(id string) (string, error) {
	id = strings.TrimSpace(id)
	if id == "" || id != slugify(id) {
		return "", ErrInvalidID
	}
	return id, nil
}

func slugify(value string) string {
	var builder strings.Builder
	previousDash := false

	for _, char := range strings.ToLower(strings.TrimSpace(value)) {
		switch {
		case (char >= 'a' && char <= 'z') || (char >= '0' && char <= '9'):
			builder.WriteRune(char)
			previousDash = false
		case char == '-' || char == '_':
			if !previousDash && builder.Len() > 0 {
				builder.WriteByte('-')
				previousDash = true
			}
		default:
			if !previousDash && builder.Len() > 0 {
				builder.WriteByte('-')
				previousDash = true
			}
		}
	}

	return strings.Trim(builder.String(), "-")
}
