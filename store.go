// store/store.go
package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"catalog-api/models"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

const (
	materialsFilePath = "materials.json"
	usersFilePath     = "users.json"
)

type CatalogStore struct {
	Materials map[string]models.Material
	Users     map[string]models.User
	mutex     sync.RWMutex
}

func NewCatalogStore() *CatalogStore {
	store := &CatalogStore{
		Materials: make(map[string]models.Material),
		Users:     make(map[string]models.User),
	}
	store.LoadMaterials()
	store.LoadUsers()
	return store
}

// === Materials ===

func (cs *CatalogStore) AddMaterial(m models.Material) error {
	cs.mutex.Lock()
	defer cs.mutex.Unlock()

	m.ID = uuid.New().String()
	m.AddedDate = time.Now()
	cs.Materials[m.ID] = m
	return cs.saveMaterials()
}

func (cs *CatalogStore) GetAllMaterials() []models.Material {
	cs.mutex.RLock()
	defer cs.mutex.RUnlock()

	var list []models.Material
	for _, m := range cs.Materials {
		list = append(list, m)
	}
	return list
}

func (cs *CatalogStore) GetMaterialByID(id string) (models.Material, bool) {
	cs.mutex.RLock()
	defer cs.mutex.RUnlock()

	m, ok := cs.Materials[id]
	return m, ok
}

func (cs *CatalogStore) UpdateMaterial(id string, m models.Material) error {
	cs.mutex.Lock()
	defer cs.mutex.Unlock()

	if _, exists := cs.Materials[id]; !exists {
		return errors.New("material not found")
	}
	m.ID = id
	cs.Materials[id] = m
	return cs.saveMaterials()
}

func (cs *CatalogStore) DeleteMaterial(id string) error {
	cs.mutex.Lock()
	defer cs.mutex.Unlock()

	if _, exists := cs.Materials[id]; !exists {
		return errors.New("material not found")
	}
	delete(cs.Materials, id)
	return cs.saveMaterials()
}

func (cs *CatalogStore) SearchMaterials(keyword string) []models.Material {
	cs.mutex.RLock()
	defer cs.mutex.RUnlock()

	var results []models.Material
	lower := strings.ToLower(keyword)
	for _, m := range cs.Materials {
		if strings.Contains(strings.ToLower(m.Name), lower) ||
			strings.Contains(strings.ToLower(m.Author), lower) ||
			strings.Contains(strings.ToLower(m.Topic), lower) {
			results = append(results, m)
		}
	}
	return results
}

func (cs *CatalogStore) FilterMaterials(materialType, topic, author, difficulty string) []models.Material {
	cs.mutex.RLock()
	defer cs.mutex.RUnlock()

	var filtered []models.Material
	for _, m := range cs.Materials {
		if materialType != "" && !strings.EqualFold(m.Type, materialType) {
			continue
		}
		if topic != "" && !strings.EqualFold(m.Topic, topic) {
			continue
		}
		if author != "" && !strings.EqualFold(m.Author, author) {
			continue
		}
		if difficulty != "" && !strings.EqualFold(m.Difficulty, difficulty) {
			continue
		}
		filtered = append(filtered, m)
	}
	return filtered
}

func (cs *CatalogStore) SortMaterials(materials []models.Material, sortBy string) []models.Material {
	sorted := make([]models.Material, len(materials))
	copy(sorted, materials)

	sort.Slice(sorted, func(i, j int) bool {
		switch strings.ToLower(sortBy) {
		case "название", "name":
			return strings.ToLower(sorted[i].Name) < strings.ToLower(sorted[j].Name)
		case "дата", "date":
			return sorted[i].AddedDate.Before(sorted[j].AddedDate)
		case "уровень", "level":
			order := map[string]int{"начальный": 1, "средний": 2, "продвинутый": 3, "эксперт": 4}
			return order[strings.ToLower(sorted[i].Difficulty)] < order[strings.ToLower(sorted[j].Difficulty)]
		default:
			return sorted[i].AddedDate.Before(sorted[j].AddedDate)
		}
	})
	return sorted
}

func (cs *CatalogStore) GetStatistics() map[string]map[string]int {
	cs.mutex.RLock()
	defer cs.mutex.RUnlock()

	stats := map[string]map[string]int{
		"types":  make(map[string]int),
		"topics": make(map[string]int),
	}

	for _, m := range cs.Materials {
		stats["types"][m.Type]++
		stats["topics"][m.Topic]++
	}
	return stats
}

// === Users ===

func (cs *CatalogStore) RegisterUser(username, password string) error {
	if len(password) < 6 {
		return errors.New("password must be at least 6 characters")
	}

	cs.mutex.Lock()
	defer cs.mutex.Unlock()

	if _, exists := cs.Users[username]; exists {
		return errors.New("user already exists")
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	cs.Users[username] = models.User{
		Username: username,
		Password: string(hashed),
	}
	return cs.saveUsers()
}

func (cs *CatalogStore) AuthenticateUser(username, password string) error {
	cs.mutex.RLock()
	defer cs.mutex.RUnlock()

	user, exists := cs.Users[username]
	if !exists {
		return errors.New("invalid credentials")
	}

	return bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
}

// === File I/O ===

func (cs *CatalogStore) LoadMaterials() {
	data, err := ioutil.ReadFile(materialsFilePath)
	if err != nil {
		if !os.IsNotExist(err) {
			fmt.Printf("⚠️ Warning: error loading materials: %v\n", err)
		}
		return
	}
	var list []models.Material
	if err := json.Unmarshal(data, &list); err != nil {
		fmt.Printf("⚠️ Warning: error parsing materials.json: %v\n", err)
		return
	}
	for _, m := range list {
		cs.Materials[m.ID] = m
	}
}

func (cs *CatalogStore) saveMaterials() error {
	var list []models.Material
	for _, m := range cs.Materials {
		list = append(list, m)
	}
	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	return ioutil.WriteFile(materialsFilePath, data, 0644)
}

func (cs *CatalogStore) LoadUsers() {
	data, err := ioutil.ReadFile(usersFilePath)
	if err != nil {
		if !os.IsNotExist(err) {
			fmt.Printf("⚠️ Warning: error loading users: %v\n", err)
		}
		return
	}
	var list []models.User
	if err := json.Unmarshal(data, &list); err != nil {
		fmt.Printf("⚠️ Warning: error parsing users.json: %v\n", err)
		return
	}
	for _, u := range list {
		cs.Users[u.Username] = u
	}
}

func (cs *CatalogStore) saveUsers() error {
	var list []models.User
	for _, u := range cs.Users {
		list = append(list, u)
	}
	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	return ioutil.WriteFile(usersFilePath, data, 0644)
}
