CREATE TABLE `items` (
	`id` integer PRIMARY KEY AUTOINCREMENT NOT NULL,
	`name` text NOT NULL,
	`status` text NOT NULL,
	`added_by_email` text NOT NULL,
	`added_by_name` text NOT NULL,
	`created_at` integer NOT NULL,
	`status_changed_by_name` text NOT NULL,
	`status_changed_at` integer NOT NULL
);
--> statement-breakpoint
CREATE INDEX `items_status_idx` ON `items` (`status`);--> statement-breakpoint
CREATE TABLE `purchases` (
	`id` integer PRIMARY KEY AUTOINCREMENT NOT NULL,
	`item_id` integer,
	`item_name` text NOT NULL,
	`bought_by_email` text NOT NULL,
	`bought_by_name` text NOT NULL,
	`bought_at` integer NOT NULL,
	FOREIGN KEY (`item_id`) REFERENCES `items`(`id`) ON UPDATE no action ON DELETE set null
);
--> statement-breakpoint
CREATE INDEX `purchases_item_idx` ON `purchases` (`item_id`);