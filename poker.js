// hello!
let users = [
  {
    name: "alice",
    bankroll: 1000,
  },
  {
    name: "bob",
    bankroll: 1000,
  },
  {
    name: "charlie",
    bankroll: 1000,
  },
  {
    name: "dave",
    bankroll: 1000,
  },
  {
    name: "eve",
    bankroll: 1000,
  },
  {
    name: "frank",
    bankroll: 1000,
  },
  {
    name: "grace",
    bankroll: 1000,
  },
  {
    name: "heidi",
    bankroll: 1000,
  },
  {
    name: "ivan",
    bankroll: 1000,
  },
  {
    name: "judy",
    bankroll: 1000,
  },
];

let deck = populateDeck(1);

const suits = ["♠", "♥", "♦", "♣"];

const tables = [createTable(6, 100)];

addPlayer(tables[0]);
addPlayer(tables[0]);
addPlayer(tables[0]);
addPlayer(tables[0]);
addPlayer(tables[0]);
addPlayer(tables[0]);
console.log(tables);

function printPlayers() {
  console.log("PLAYERS: ");
  for (const player of tables[0].players) {
    console.log(
      player.name,
      player.bankroll,
      player.cards.map((card) => formatCard(card)),
      player.bet,
      player.isFolded ? "Fold" : "",
    );
  }
}

let roundIndex = 0;
// game loop
while (true) {
  let blindButtonIndex = -1;

  if (roundIndex == 0) {
    blindButtonIndex = passButton(tables[0], blindButtonIndex);
    dealCards(tables[0]);
    placeInitialBets(tables[0], blindButtonIndex);
    printPlayers();
  }

  if (roundIndex == 1) {
    dealFlop(tables[0]);
    placeBets(tables[0]);
  }

  if (roundIndex == 1) {
    break;
  }
  roundIndex++;
}

function dealFlop(table) {
  dealOpenCard(table);
  dealOpenCard(table);
  dealOpenCard(table);
  console.log(
    "table cards: ",
    table.openCards.map((card) => formatCard(card)),
  );
}

function placeInitialBets(table, blindIndex) {
  for (let i = 0; i < table.players.length; i++) {
    if (i == blindIndex || i == blindIndex + 1) {
      continue;
    }
    // 50/50 chance
    const willBet = Math.random() < 0.5;
    if (table.players[i].bankroll > 0 && willBet) {
      const bet = 200;
      makeBet(table.players[i], bet);
    } else {
      foldPlayer(table.players[i]);
    }
  }
  let highestbet = 0;
  for (const player of table.players) {
    if ((player.bet || 0) > highestbet) highestbet = player.bet || 0;
  }
  for (const player of table.players) {
    if (!player.isFolded && (player.bet || 0) != highestbet) {
      const willBet = Math.random() < 0.5;
      if (player.bankroll > 0 && willBet) {
        makeBet(player, highestbet - (player.bet || 0));
      } else {
        foldPlayer(player);
      }
    }
  }
}

function placeBets(table) {
  for (let i = 0; i < table.players.length; i++) {
    if (table.players[i].isFolded) {
      continue;
    }
    // 50/50 chance
    const willBet = Math.random() < 0.5;
    if (table.players[i].bankroll > 0 && willBet) {
      const bet = 200;
      makeBet(table.players[i], bet);
    } else {
      foldPlayer(table.players[i]);
    }
  }
  let highestbet = 0;
  for (const player of table.players) {
    if ((player.bet || 0) > highestbet) highestbet = player.bet || 0;
  }
  for (const player of table.players) {
    if (!player.isFolded && (player.bet || 0) != highestbet) {
      const willBet = Math.random() < 0.5;
      if (player.bankroll > 0 && willBet) {
        makeBet(player, highestbet - (player.bet || 0));
      } else {
        foldPlayer(player);
      }
    }
  }
}

function foldPlayer(player) {
  player.isFolded = true;
  console.log(player.name + " folds");
}

function passButton(table, blindIndex) {
  blindIndex = (blindIndex + 1) % table.players.length;
  console.log(table.players[blindIndex].name + " has the button");
  makeBet(table.players[blindIndex], table.blinds);
  makeBet(
    table.players[(blindIndex + 1) % table.players.length],
    table.blinds / 2,
  );
  return blindIndex;
}

function makeBet(player, bet) {
  player.bankroll -= bet;
  player.bet = player.bet || 0;
  player.bet += bet;
  console.log(player.name + " bets " + bet + " total: " + player.bet);
}

function dealCards(table) {
  for (let i = 0; i < 2; i++) {
    for (const player of table.players) {
      dealCard(player);
    }
  }
}

function dealOpenCard(table) {
  const randomCardIndex = Math.floor(Math.random() * deck.length);
  const randomCard = deck[randomCardIndex];
  deck = deck.filter((card) => card !== randomCard);
  table.openCards = table.openCards || [];
  table.openCards.push(randomCard);
}

function dealCard(player) {
  const randomCardIndex = Math.floor(Math.random() * deck.length);
  const randomCard = deck[randomCardIndex];
  deck = deck.filter((card) => card !== randomCard);
  player.cards = player.cards || [];
  player.cards.push(randomCard);
}

function addPlayer(table) {
  const randomUserIndex = Math.floor(Math.random() * users.length);
  const randomUser = users[randomUserIndex];
  users = users.filter((user) => user.name !== randomUser.name);

  table.players.push(randomUser);
}

function populateDeck(deckCount) {
  const deck = [];

  for (let i = 0; i < deckCount; i++) {
    for (let j = 1; j <= 4; j++) {
      for (let rank = 0; rank <= 12; rank++) {
        deck.push(j * 13 - 13 + rank);
      }
    }
  }

  return deck;
}

function formatCard(card) {
  let rank = (card % 13) + 1;
  let suit = Math.floor(card / 13);

  if (rank == 13) rank = "K";
  if (rank == 12) rank = "Q";
  if (rank == 11) rank = "J";
  if (rank == 1) rank = "A";

  return suits[suit] + rank;
}

function createTable(seats, blinds) {
  const dealer = {};
  const table = { seats, dealer, blinds, players: [] };
  return table;
}
