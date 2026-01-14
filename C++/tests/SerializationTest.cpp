#include <gtest/gtest.h>

#include "../Array.h"
#include "../SinglyList.h"
#include "../DoublyList.h"
#include "../Stack.h"
#include "../Queue.h"
#include "../CBT.h"
#include "../Hash.h"

#include "../ArraySerialize.h"
#include "../SinglyListSerialize.h"
#include "../DoublyListSerialize.h"
#include "../StackSerialize.h"
#include "../QueueSerialize.h"
#include "../CBTSerialize.h"
#include "../HashSerialize.h"

/* ======================= ARRAY ======================= */

TEST(ArrayTest, TextSerialization) {
    Array arr;
    arr.addEnd("Москва");
    arr.addEnd("Лондон");
    arr.addEnd("Токио");
    arr.addEnd("Париж");

    ArraySerializer::saveToFile(arr, "Array.txt");

    Array loaded;
    ArraySerializer::loadFromFile(loaded, "Array.txt");

    EXPECT_EQ(loaded.lenArr(), 4);
    EXPECT_EQ(loaded.getAt(0), "Москва");
    EXPECT_EQ(loaded.getAt(1), "Лондон");
    EXPECT_EQ(loaded.getAt(3), "Париж");
}

TEST(ArrayTest, BinarySerialization) {
    Array arr;
    arr.addEnd("Москва");
    arr.addEnd("Лондон");

    ArraySerializer::saveToBinaryFile(arr, "Array.bin");

    Array loaded;
    ArraySerializer::loadFromBinaryFile(loaded, "Array.bin");

    EXPECT_EQ(loaded.lenArr(), 2);
    EXPECT_EQ(loaded.getAt(0), "Москва");
    EXPECT_EQ(loaded.getAt(1), "Лондон");
}

/* ======================= SINGLY LIST ======================= */

TEST(SinglyListTest, TextSerialization) {
    SinglyList list;
    list.addTail("Берлин");
    list.addTail("Мадрид");
    list.addTail("Рим");

    SinglyListSerializer::saveToFile(list, "SinglyList.txt");

    SinglyList loaded;
    SinglyListSerializer::loadFromFile(loaded, "SinglyList.txt");

    EXPECT_TRUE(loaded.findValue("Берлин"));
    EXPECT_TRUE(loaded.findValue("Мадрид"));
    EXPECT_TRUE(loaded.findValue("Рим"));
}

TEST(SinglyListTest, BinarySerialization) {
    SinglyList list;
    list.addTail("Берлин");

    SinglyListSerializer::saveToBinaryFile(list, "SinglyList.bin");

    SinglyList loaded;
    SinglyListSerializer::loadFromBinaryFile(loaded, "SinglyList.bin");

    EXPECT_TRUE(loaded.findValue("Берлин"));
}

/* ======================= DOUBLY LIST ======================= */

TEST(DoublyListTest, TextSerialization) {
    DoublyList list;
    list.addTail("Пекин");
    list.addTail("Сеул");

    DoublyListSerializer::saveToFile(list, "DoublyList.txt");

    DoublyList loaded;
    DoublyListSerializer::loadFromFile(loaded, "DoublyList.txt");

    EXPECT_TRUE(loaded.contains("Пекин"));
    EXPECT_TRUE(loaded.contains("Сеул"));
}

TEST(DoublyListTest, BinarySerialization) {
    DoublyList list;
    list.addTail("Бангкок");

    DoublyListSerializer::saveToBinaryFile(list, "DoublyList.bin");

    DoublyList loaded;
    DoublyListSerializer::loadFromBinaryFile(loaded, "DoublyList.bin");

    EXPECT_TRUE(loaded.contains("Бангкок"));
}

/* ======================= STACK ======================= */

TEST(StackTest, TextSerialization) {
    Stack st;
    st.push("Осло");
    st.push("Стокгольм");
    st.push("Копенгаген");

    StackSerializer::saveToFile(st, "stack.txt");

    Stack loaded;
    StackSerializer::loadFromFile(loaded, "stack.txt");

    EXPECT_EQ(loaded.pop(), "Копенгаген");
    EXPECT_EQ(loaded.pop(), "Стокгольм");
    EXPECT_EQ(loaded.pop(), "Осло");
}

TEST(StackTest, BinarySerialization) {
    Stack st;
    st.push("A");
    st.push("B");

    StackSerializer::saveToBinaryFile(st, "stack.bin");

    Stack loaded;
    StackSerializer::loadFromBinaryFile(loaded, "stack.bin");

    EXPECT_EQ(loaded.pop(), "B");
    EXPECT_EQ(loaded.pop(), "A");
}

/* ======================= QUEUE ======================= */

TEST(QueueTest, TextSerialization) {
    Queue q;
    q.push("Дели");
    q.push("Мумбаи");
    q.push("Калькутта");

    QueueSerializer::saveToFile(q, "queue.txt");

    Queue loaded;
    QueueSerializer::loadFromFile(loaded, "queue.txt");

    EXPECT_EQ(loaded.pop(), "Дели");
    EXPECT_EQ(loaded.pop(), "Мумбаи");
    EXPECT_EQ(loaded.pop(), "Калькутта");
}

TEST(QueueTest, BinarySerialization) {
    Queue q;
    q.push("A");
    q.push("B");

    QueueSerializer::saveToBinaryFile(q, "queue.bin");

    Queue loaded;
    QueueSerializer::loadFromBinaryFile(loaded, "queue.bin");

    EXPECT_EQ(loaded.pop(), "A");
    EXPECT_EQ(loaded.pop(), "B");
}

/* ======================= CBT ======================= */

TEST(CBTTest, Serialization) {
    CompleteBinaryTree tree;
    tree.insert(50);
    tree.insert(30);
    tree.insert(70);

    CBTSerializer::saveToBinaryFile(tree, "cbt.bin");

    CompleteBinaryTree loaded;
    CBTSerializer::loadFromBinaryFile(loaded, "cbt.bin");

    EXPECT_TRUE(loaded.search(50));
    EXPECT_TRUE(loaded.search(30));
    EXPECT_TRUE(loaded.search(70));
}

/* ======================= HASH TABLES ======================= */

TEST(HashTest, ChainHashSerialization) {
    Hash h(10);
    h.insert("key1", "value1");
    h.insert("key2", "value2");

    HashSerializer::saveToBinaryFile(h, "hash.bin");

    Hash loaded(10);
    HashSerializer::loadFromBinaryFile(loaded, "hash.bin");

    EXPECT_EQ(loaded.find("key1"), "value1");
    EXPECT_EQ(loaded.find("key2"), "value2");
}

TEST(HashTest, OpenHashSerialization) {
    OpenHash h(10);
    h.insert("k1", "v1");
    h.insert("k2", "v2");

    HashSerializer::saveToFile(h, "openhash.txt");

    OpenHash loaded(10);
    HashSerializer::loadFromFile(loaded, "openhash.txt");

    EXPECT_EQ(loaded.find("k1"), "v1");
    EXPECT_EQ(loaded.find("k2"), "v2");
}
