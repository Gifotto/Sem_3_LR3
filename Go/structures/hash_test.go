package structures

import (
	"testing"
)

func TestNewChainHash(t *testing.T) {
	ch := NewChainHash(10)
	if ch == nil {
		t.Error("NewChainHash returned nil")
	}
	if ch.Cap() != 10 {
		t.Errorf("Expected capacity 10, got %d", ch.Cap())
	}
}

func TestChainHash_InsertAndFind(t *testing.T) {
	ch := NewChainHash(5)

	ch.Insert("key1", "value1")
	val := ch.Find("key1")
	if val != "value1" {
		t.Errorf("Expected value1, got %s", val)
	}

	ch.Insert("key1", "value2")
	val = ch.Find("key1")
	if val != "value2" {
		t.Errorf("Expected value2, got %s", val)
	}

	ch.Insert("key2", "value2")
	val = ch.Find("key2")
	if val != "value2" {
		t.Errorf("Expected value2 for key2, got %s", val)
	}

	val = ch.Find("nonexistent")
	if val != "" {
		t.Errorf("Expected empty string for nonexistent key, got %s", val)
	}
}

func TestChainHash_Delete(t *testing.T) {
	ch := NewChainHash(5)

	deleted := ch.Delete("key1")
	if deleted {
		t.Error("Delete from empty table should return false")
	}

	ch.Insert("key1", "value1")
	deleted = ch.Delete("key1")
	if !deleted {
		t.Error("Delete should return true for existing key")
	}
	val := ch.Find("key1")
	if val != "" {
		t.Errorf("Expected empty string after delete, got %s", val)
	}

	ch.Insert("key2", "value2")
	deleted = ch.Delete("key3")
	if deleted {
		t.Error("Delete should return false for nonexistent key")
	}

	ch.Insert("a", "val1")
	ch.Insert("b", "val2")
	ch.Insert("c", "val3")
	deleted = ch.Delete("b")
	if !deleted {
		t.Error("Delete from middle of chain should succeed")
	}
}

func TestChainHash_DeleteHeadOfChain(t *testing.T) {
	ch := NewChainHash(5)
	

	ch.Insert("key1", "value1")
	ch.Insert("key2", "value2")
	ch.Insert("key3", "value3")
	

	deleted := ch.Delete("key1")
	if !deleted {
		t.Error("Should delete head of chain")
	}
	

	val := ch.Find("key2")
	if val == "" {
		t.Error("Other elements should still be accessible")
	}
}

func TestChainHash_CollisionHandling(t *testing.T) {

	ch := NewChainHash(2)
	

	ch.Insert("a", "1")
	ch.Insert("b", "2")
	ch.Insert("c", "3")
	ch.Insert("d", "4")
	

	testCases := map[string]string{
		"a": "1",
		"b": "2",
		"c": "3",
		"d": "4",
	}
	
	for key, expected := range testCases {
		val := ch.Find(key)
		if val != expected {
			t.Errorf("For key %s expected %s, got %s", key, expected, val)
		}
	}
	
	ch.Delete("b")
	if ch.Find("b") != "" {
		t.Error("Deleted key should not be found")
	}
	
	if ch.Find("c") != "3" {
		t.Error("Other keys in chain should still be accessible")
	}
}

func TestChainHash_PrintEmpty(t *testing.T) {
	ch := NewChainHash(3)
	ch.Print()
}

func TestChainHash_PrintWithData(t *testing.T) {
	ch := NewChainHash(3)
	ch.Insert("k1", "v1")
	ch.Insert("k2", "v2")
	ch.Print()
}

func TestNewOpenHash(t *testing.T) {
	oh := NewOpenHash(10)
	if oh == nil {
		t.Error("NewOpenHash returned nil")
	}
	if oh.Cap() != 10 {
		t.Errorf("Expected capacity 10, got %d", oh.Cap())
	}
}

func TestOpenHash_InsertAndFind(t *testing.T) {
	oh := NewOpenHash(5)

	oh.Insert("key1", "value1")
	val := oh.Find("key1")
	if val != "value1" {
		t.Errorf("Expected value1, got %s", val)
	}

	oh.Insert("key1", "value2")
	val = oh.Find("key1")
	if val != "value2" {
		t.Errorf("Expected value2, got %s", val)
	}

	oh.Insert("key2", "value2")
	val = oh.Find("key2")
	if val != "value2" {
		t.Errorf("Expected value2 for key2, got %s", val)
	}

	val = oh.Find("nonexistent")
	if val != "" {
		t.Errorf("Expected empty string for nonexistent key, got %s", val)
	}
}

func TestOpenHash_Delete(t *testing.T) {
	oh := NewOpenHash(5)

	deleted := oh.Delete("key1")
	if deleted {
		t.Error("Delete from empty table should return false")
	}

	oh.Insert("key1", "value1")
	deleted = oh.Delete("key1")
	if !deleted {
		t.Error("Delete should return true for existing key")
	}
	val := oh.Find("key1")
	if val != "" {
		t.Errorf("Expected empty string after delete, got %s", val)
	}

	oh.Print() 
 
	oh.Insert("key2", "value2")
	val = oh.Find("key2")
	if val != "value2" {
		t.Errorf("Expected value2 after insert on deleted slot, got %s", val)
	}

	deleted = oh.Delete("key3")
	if deleted {
		t.Error("Delete should return false for nonexistent key")
	}
}

func TestOpenHash_LinearProbing(t *testing.T) {
	oh := NewOpenHash(4) 

	oh.Insert("a", "1")
	oh.Insert("b", "2")
	oh.Insert("c", "3")

	if oh.Find("a") != "1" {
		t.Error("Failed to find 'a'")
	}
	if oh.Find("b") != "2" {
		t.Error("Failed to find 'b'")
	}
	if oh.Find("c") != "3" {
		t.Error("Failed to find 'c'")
	}

	oh.Delete("b")
	if oh.Find("b") != "" {
		t.Error("Deleted key 'b' should not be found")
	}
}

func TestOpenHash_TableFull(t *testing.T) {
	oh := NewOpenHash(3)
	
	oh.Insert("a", "1")
	oh.Insert("b", "2")
	oh.Insert("c", "3")
	
	oh.Insert("d", "4")
	
	if oh.Find("a") != "1" || oh.Find("b") != "2" || oh.Find("c") != "3" {
		t.Error("Original elements should remain")
	}
}

func TestOpenHash_CircularProbing(t *testing.T) {
	oh := NewOpenHash(5)
	
	oh.Insert("key1", "v1") 
	oh.Insert("key2", "v2") 
	oh.Insert("key3", "v3")
	oh.Insert("key4", "v4")
	
	oh.Insert("key5", "v5") 
}

func TestOpenHash_ReuseDeletedSlot(t *testing.T) {
	oh := NewOpenHash(5)
	
	oh.Insert("key1", "v1")
	oh.Insert("key2", "v2")
	oh.Delete("key1")
	
	oh.Insert("key3", "v3")
	
	if oh.Find("key2") != "v2" {
		t.Error("key2 should still be accessible")
	}
	if oh.Find("key3") != "v3" {
		t.Error("key3 should be found in reused slot")
	}
}

func TestOpenHash_PrintEmpty(t *testing.T) {
	oh := NewOpenHash(3)
	oh.Print()
}

func TestOpenHash_PrintWithDeleted(t *testing.T) {
    oh := NewOpenHash(3)
    oh.Insert("k1", "v1")
    oh.Delete("k1")
    oh.Print() // Should show deleted slot
}

func TestChainHash_ZeroCapacity(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Log("Expected panic for zero capacity")
		}
	}()
	
	_ = NewChainHash(0)
	t.Error("Should have panicked for zero capacity")
}

func TestChainHash_NegativeHash(t *testing.T) {
	ch := NewChainHash(5)
	
	ch.Insert("test", "value")
	ch.Insert("TEST", "VALUE") 
	
	ch.Find("test")
	ch.Find("TEST")
	ch.Delete("test")
}

func TestOpenHash_WrapAround(t *testing.T) {
	oh := NewOpenHash(4)
	
	oh.Insert("a", "1")
	oh.Insert("b", "2")
	oh.Insert("c", "3")
	oh.Delete("b")
	
	val := oh.Find("c")
	if val != "3" {
		t.Errorf("Expected '3', got '%s'", val)
	}
	
	oh.Insert("d", "4")
	if oh.Find("d") != "4" {
		t.Error("New key should be inserted in deleted slot")
	}
}

func TestBothHashTablesComparison(t *testing.T) {
	keys := []string{"apple", "banana", "cherry", "date", "elderberry"}
	values := []string{"red", "yellow", "purple", "brown", "black"}
	
	ch := NewChainHash(7)
	oh := NewOpenHash(7)
	
	for i, key := range keys {
		ch.Insert(key, values[i])
		oh.Insert(key, values[i])
	}
	
	for i, key := range keys {
		chVal := ch.Find(key)
		ohVal := oh.Find(key)
		
		if chVal != values[i] {
			t.Errorf("ChainHash: for key %s expected %s, got %s", key, values[i], chVal)
		}
		if ohVal != values[i] {
			t.Errorf("OpenHash: for key %s expected %s, got %s", key, values[i], ohVal)
		}
		if chVal != ohVal {
			t.Errorf("Mismatch for key %s: ChainHash=%s, OpenHash=%s", key, chVal, ohVal)
		}
	}
	
	ch.Delete("banana")
	oh.Delete("banana")
	
	if ch.Find("banana") != "" {
		t.Error("ChainHash: banana should be deleted")
	}
	if oh.Find("banana") != "" {
		t.Error("OpenHash: banana should be deleted")
	}
	
	if ch.Find("apple") != "red" {
		t.Error("ChainHash: apple should still exist")
	}
	if oh.Find("apple") != "red" {
		t.Error("OpenHash: apple should still exist")
	}
}

func TestPrintMethods(t *testing.T) {
	
	ch := NewChainHash(5)
	ch.Print()
	
	ch.Insert("a", "1")
	ch.Print() 
 
	ch.Insert("b", "2")
	ch.Insert("c", "3")
	ch.Print() 

	oh := NewOpenHash(5)
	oh.Print()
	
	oh.Insert("x", "10")
	oh.Print() 
	
	oh.Insert("y", "20")
	oh.Insert("z", "30")
	oh.Print() 
	
	oh.Delete("y")
	oh.Print() 
}

func TestOpenHashFullTableBehavior(t *testing.T) {
	oh := NewOpenHash(3)
	
	oh.Insert("k1", "v1")
	oh.Insert("k2", "v2")
	oh.Insert("k3", "v3")
	
	oh.Print()
	
	oh.Insert("k4", "v4")
	

	oh.Delete("k2")
	oh.Insert("k5", "v5") 
	
	if oh.Find("k5") != "v5" {
		t.Error("Should be able to insert after delete in full table")
	}
}