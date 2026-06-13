SELECT 
    book.*,
    authors.name,
    COUNT(libs.library_id) AS libs_count
FROM books
LEFT JOIN authors ON authors.id = book.author_id 
LEFT JOIN libs ON libs.book_id = book.id 
GROUP BY book.id, authors.name
ORDER BY book.id DESC

-- library inventory
-- library_id
-- book_id
-- WHERE book.id < $1