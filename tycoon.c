//simplified C code implementation for a text-based Millionaire Tycoon game. This version includes property purchasing, rent payments, and basic gameplay mechanics:

#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <time.h>
#include <stdbool.h>

#define MAX_PROPERTIES 20
#define MAX_PLAYERS 4
#define START_MONEY 1500
#define BOARD_SIZE 24

typedef struct {
    char name[50];
    int price;
    int rent;
    int owner; // -1 = unowned, 0-3 = player ID
} Property;

typedef struct {
    char name[50];
    int position;
    int money;
    bool bankrupt;
} Player;

Property properties[MAX_PROPERTIES];
Player players[MAX_PLAYERS];
int num_players = 0;
int current_player = 0;

// Initialize game board properties
void initialize_properties() {
    char *names[MAX_PROPERTIES] = {
        "Start", "Old Kent Road", "Community Chest", "Whitechapel Road",
        "Income Tax", "Kings Cross Station", "The Angel Islington", "Chance",
        "Euston Road", "Pentonville Road", "Jail", "Pall Mall",
        "Electric Company", "Whitehall", "Northumberland Avenue", "Marylebone Station",
        "Bow Street", "Community Chest", "Marlborough Street", "Vine Street",
        "Free Parking", "Strand", "Chance", "Fleet Street"
    };

    int prices[MAX_PROPERTIES] = {
        0, 60, 0, 60,
        200, 200, 100, 0,
        100, 120, 0, 140,
        150, 140, 160, 200,
        180, 0, 180, 200,
        0, 220, 0, 220
    };

    int rents[MAX_PROPERTIES] = {
        0, 4, 0, 4,
        0, 25, 6, 0,
        6, 8, 0, 10,
        0, 10, 12, 25,
        14, 0, 14, 16,
        0, 18, 0, 18
    };

    for (int i = 0; i < BOARD_SIZE; i++) {
        strcpy(properties[i].name, names[i]);
        properties[i].price = prices[i];
        properties[i].rent = rents[i];
        properties[i].owner = -1;
    }
}

// Roll a six-sided die
int roll_die() {
    return rand() % 6 + 1;
}

// Display current game board
void display_board() {
    printf("\n===== MILLIONAIRE TYCOON =====\n");
    for (int i = 0; i < BOARD_SIZE; i++) {
        printf("%2d. %-25s", i, properties[i].name);

        if (properties[i].owner == -1) {
            printf(" [Price: $%d]", properties[i].price);
        } else if (properties[i].owner >= 0) {
            printf(" [Owner: %s]", players[properties[i].owner].name);
        }

        // Show player positions
        for (int p = 0; p < num_players; p++) {
            if (players[p].position == i && !players[p].bankrupt) {
                printf(" <%s>", players[p].name);
            }
        }
        printf("\n");
    }
    printf("==============================\n");
}

// Handle property landing logic
void handle_property(int player_id, int property_id) {
    Player *player = &players[player_id];
    Property *prop = &properties[property_id];

    printf("\n%s landed on %s\n", player->name, prop->name);

    if (prop->owner == -1) {
        // Property is unowned
        if (player->money >= prop->price) {
            printf("Buy for $%d? (y/n): ", prop->price);
            char choice;
            scanf(" %c", &choice);

            if (choice == 'y' || choice == 'Y') {
                player->money -= prop->price;
                prop->owner = player_id;
                printf("%s bought %s!\n", player->name, prop->name);
            }
        } else {
            printf("Not enough money to buy %s!\n", prop->name);
        }
    } else if (prop->owner != player_id) {
        // Pay rent to owner
        Player *owner = &players[prop->owner];
        int rent = prop->rent;

        printf("%s pays $%d rent to %s\n", player->name, rent, owner->name);
        player->money -= rent;
        owner->money += rent;

        if (player->money < 0) {
            printf("%s is BANKRUPT!\n", player->name);
            player->bankrupt = true;
        }
    }
}

// Handle special spaces
void handle_special_space(int player_id, int position) {
    Player *player = &players[player_id];

    switch(position) {
        case 0: // Start
            player->money += 200;
            printf("%s passed Start! Collect $200\n", player->name);
            break;
        case 4: // Income Tax
            player->money -= 200;
            printf("%s paid Income Tax of $200\n", player->name);
            break;
        case 10: // Jail
            printf("%s is just visiting Jail\n", player->name);
            break;
        case 20: // Free Parking
            printf("%s is resting at Free Parking\n", player->name);
            break;
    }
}

// Main game turn logic
void player_turn(int player_id) {
    Player *player = &players[player_id];

    if (player->bankrupt) return;

    printf("\n--- %s's turn ---\n", player->name);
    printf("Money: $%d\n", player->money);
    printf("Press Enter to roll the dice...");
    getchar();

    int roll = roll_die();
    printf("%s rolled a %d\n", player->name, roll);

    player->position = (player->position + roll) % BOARD_SIZE;

    if (player->position == 0) {
        player->money += 200; // Collect $200 for passing Start
    }

    // Handle different space types
    if (properties[player->position].price > 0) {
        handle_property(player_id, player->position);
    } else {
        handle_special_space(player_id, player->position);
    }
}

// Check game over condition
bool check_game_over() {
    int active_players = 0;
    for (int i = 0; i < num_players; i++) {
        if (!players[i].bankrupt) active_players++;
    }
    return active_players <= 1;
}

// Find and display winner
void declare_winner() {
    for (int i = 0; i < num_players; i++) {
        if (!players[i].bankrupt) {
            printf("\n================================\n");
            printf("  %s WINS THE MILLIONAIRE TYCOON GAME!\n", players[i].name);
            printf("  Final wealth: $%d\n", players[i].money);
            printf("================================\n");
            return;
        }
    }
}

int main() {
    srand(time(NULL));

    printf("=== MILLIONAIRE TYCOON GAME ===\n");
    printf("Enter number of players (2-4): ");
    scanf("%d", &num_players);

    if (num_players < 2 || num_players > 4) {
        printf("Invalid number of players. Exiting.\n");
        return 1;
    }

    for (int i = 0; i < num_players; i++) {
        printf("Enter name for Player %d: ", i+1);
        scanf("%s", players[i].name);
        players[i].position = 0;
        players[i].money = START_MONEY;
        players[i].bankrupt = false;
    }

    initialize_properties();

    while (1) {
        display_board();
        player_turn(current_player);

        if (check_game_over()) {
            declare_winner();
            break;
        }

        current_player = (current_player + 1) % num_players;
    }

    return 0;
}
