#include "tasks.h"

#include <istream>
#include <ostream>
#include <stdexcept>

#include "fbt.h"

void recoverTree(std::istream& input, std::ostream& output) {
    Array items;
    std::string token;
    while (input >> token) items.push(token);

    // Загружаем уровни дерева, сохраняя исходные связи
    FullBinaryTree tree;
    if (!tree.load(items, false)) throw std::runtime_error("invalid level-order tree");
    if (!tree.recoverSearchOrder()) throw std::runtime_error("cannot recover the tree with one swap");
    const std::string restored = tree.serialize();
    output << (restored.empty() ? "#" : restored) << '\n';
}
