#include "hash_table.h"

#include "lru_entry.h"

template <class Value>
HashTable<Value>::HashTable(Probing method)
    : method(method), slots(std::make_unique<Slot[]>(capacity)) {}

template <class Value>
Value* HashTable<Value>::find(const std::string& key) {
    const auto place = locate(key);
    return place.found ? &slots[place.index].value : nullptr;
}

template <class Value>
void HashTable<Value>::put(const std::string& key, const Value& value) {
    auto place = locate(key);
    if (!place.found && occupied >= capacity * 3 / 4) {
        // При малом числе ключей достаточно убрать метки удаления
        rehash(size >= capacity / 2 ? capacity * 2 : capacity);
        place = locate(key);
    }
    store(place, key, value);
}

template <class Value>
bool HashTable<Value>::erase(const std::string& key) {
    const auto place = locate(key);
    if (!place.found) return false;
    Slot& slot = slots[place.index];
    slot.key.clear();
    slot.value = Value{};
    // Поиск должен проходить через удалённую ячейку дальше
    slot.state = State::Deleted;
    --size;
    return true;
}

template <class Value>
std::size_t HashTable<Value>::probeCount() const {
    return probes;
}

template <class Value>
void HashTable<Value>::resetProbeCount() {
    probes = 0;
}

template <class Value>
std::uint64_t HashTable<Value>::hash(const std::string& key) {
    std::uint64_t result = 14695981039346656037ULL;
    for (unsigned char byte : key) {
        result ^= byte;
        result *= 1099511628211ULL;
    }
    return result;
}

template <class Value>
typename HashTable<Value>::Location HashTable<Value>::locate(const std::string& key) {
    const auto code = hash(key);
    const std::size_t mask = capacity - 1;
    std::size_t index = code & mask;
    // При ёмкости степени двойки нечётный шаг обходит все ячейки
    const std::size_t step = method == Probing::Linear ? 1 :
                             ((code >> 32) & mask) | 1;
    std::size_t deleted = capacity;
    for (;;) {
        ++probes;
        const Slot& slot = slots[index];
        if (slot.state == State::Empty) {
            return {deleted == capacity ? index : deleted, false};
        }
        if (slot.state == State::Full && slot.key == key) return {index, true};
        // Запоминаем место вставки, но проверяем, нет ли ключа дальше
        if (slot.state == State::Deleted && deleted == capacity) deleted = index;
        index = (index + step) & mask;
    }
}

template <class Value>
void HashTable<Value>::store(Location place, const std::string& key, const Value& value) {
    Slot& slot = slots[place.index];
    if (!place.found) {
        slot.key = key;
        if (slot.state == State::Empty) ++occupied;
        ++size;
    }
    slot.value = value;
    slot.state = State::Full;
}

template <class Value>
void HashTable<Value>::rehash(std::size_t newCapacity) {
    auto replacement = std::make_unique<Slot[]>(newCapacity);
    slots.swap(replacement);
    const auto oldCapacity = capacity;
    capacity = newCapacity;
    size = occupied = 0;
    // В новый массив переносим только действующие ключи
    for (std::size_t i = 0; i < oldCapacity; ++i) {
        const Slot& slot = replacement[i];
        if (slot.state == State::Full) store(locate(slot.key), slot.key, slot.value);
    }
}

// Создаём реализации шаблона для типов, используемых в заданиях
template class HashTable<int>;
template class HashTable<LruEntry>;
