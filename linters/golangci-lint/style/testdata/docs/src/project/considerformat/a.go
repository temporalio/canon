package considerformat

// CONSIDER: no name. // want `write CONSIDERs as "CONSIDER\(<name>\): <description>"`

// CONSIDER(bob): fine.

/* CONSIDER(bob): fine in a block comment too. */

/* CONSIDER using x */ // want `write CONSIDERs as "CONSIDER\(<name>\): <description>"`

/* CONSIDER() empty: */ // want `write CONSIDERs`

// CONSIDERATION is not the prefix.

/* CONSIDER( bob): spaced name */ // want `write CONSIDERs`

/* CONSIDER(bob) missing colon */ // want `write CONSIDERs`

/* CONSIDER(bob: unclosed */ // want `write CONSIDERs`

/* CONSIDER(bob):no space */ // want `write CONSIDERs`

/* CONSIDER(bob): */ // want `write CONSIDERs`
