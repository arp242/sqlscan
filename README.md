sqltoken is a Go package to break an SQL string into a token array.

Fork of github.com/muir/sqltoken, but has no external dependencies and removes
MySQL DELIMITER support, which complicates parsing quite a lot and seems like a
fairly questionable feature in the first place.
