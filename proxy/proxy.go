package proxy

import "fmt"

type Database interface {
	Query(sql string) string
}

type RealDatabase struct{}

func (db *RealDatabase) Query(sql string) string {
	fmt.Println("Выполнение сложного запроса к базе данных...")
	return fmt.Sprintf("Результат запроса: %s", sql)
}

type DatabaseProxy struct {
	realDatabase *RealDatabase
	cache        map[string]string
}

func (p *DatabaseProxy) Query(sql string) string {
	if p.realDatabase == nil {
		fmt.Println("Создание реальной базы данных...")
		p.realDatabase = &RealDatabase{}
		p.cache = make(map[string]string)
	}

	if result, found := p.cache[sql]; found {
		fmt.Println("Возвращаем результат из кэша")
		return result
	}

	result := p.realDatabase.Query(sql)
	p.cache[sql] = result
	return result
}
