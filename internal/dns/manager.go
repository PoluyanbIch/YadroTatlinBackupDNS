package dns

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
	"sync"
)

type Manager struct {
	filePath string
	mu       sync.Mutex
}

func NewManager(filePath string) *Manager {
	return &Manager{
		filePath: filePath,
	}
}

func ValidateIP(ipStr string) error {
	if net.ParseIP(ipStr) == nil {
		return ErrInvalidIP
	}
	return nil
}

func (m *Manager) List() ([]string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	return m.listUnlocked()
}

func (m *Manager) listUnlocked() ([]string, error) {
	file, err := os.Open(m.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, fmt.Errorf("%w: %w", ErrOpenFile, err)
	}
	defer file.Close()

	var servers []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "nameserver ") {
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				servers = append(servers, parts[1])
			}
		}
	}
	return servers, scanner.Err()
}

func (m *Manager) Add(ip string) error {
	if err := ValidateIP(ip); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	servers, err := m.listUnlocked()
	if err != nil {
		return err
	}
	for _, s := range servers {
		if s == ip {
			return nil
		}
	}
	f, err := os.OpenFile(m.filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrOpenFile, err)
	}
	defer f.Close()

	_, err = f.WriteString(fmt.Sprintf("nameserver %s\n", ip))
	return err
}

func (m *Manager) Remove(ip string) error {
	if err := ValidateIP(ip); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()

	data, err := os.ReadFile(m.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	lines := strings.Split(string(data), "\n")
	var newLines []string
	modified := false

	for _, line := range lines {
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, "nameserver ") {
			parts := strings.Fields(trim)
			if len(parts) >= 2 && parts[1] == ip {
				modified = true
				continue
			}
		}
		newLines = append(newLines, line)
	}
	if !modified {
		return nil
	}
	out := strings.Join(newLines, "\n")
	return os.WriteFile(m.filePath, []byte(out), 0644)
}
