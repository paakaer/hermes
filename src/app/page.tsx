import { Suspense } from "react";
import { getDb } from "@/db/client";
import { listNeeded, listRecentlyBought, MAX_NAME_LENGTH } from "@/db/items";
import type { Item } from "@/db/schema";
import { firstName, requireUser } from "@/lib/session";
import { timeAgo } from "@/lib/format";
import { addItemAction, deleteItemAction, setStatusAction, signOutAction } from "./actions";

export default function Home() {
  return (
    <main className="page">
      <Suspense fallback={<p className="muted">Caricamento…</p>}>
        <HouseList />
      </Suspense>
    </main>
  );
}

const STATUS_LABEL = { low: "Sta finendo", out: "Finito", bought: "Comprato" } as const;

async function HouseList() {
  const user = await requireUser();
  const db = getDb();
  const needed = listNeeded(db);
  const bought = listRecentlyBought(db);
  const now = new Date();

  return (
    <>
      <header className="topbar">
        <h1>Hermes</h1>
        <form action={signOutAction}>
          <span className="muted">{firstName(user.name)}</span>{" "}
          <button className="link" type="submit">Esci</button>
        </form>
      </header>

      <form action={addItemAction} className="add">
        <input
          name="name"
          placeholder="Cosa manca? (es. latte)"
          aria-label="Nome del prodotto"
          maxLength={MAX_NAME_LENGTH}
          autoComplete="off"
          required
        />
        <div className="add-buttons">
          <button type="submit" name="status" value="low" className="btn low">Sta finendo</button>
          <button type="submit" name="status" value="out" className="btn out">Finito</button>
        </div>
      </form>

      <section>
        <h2>Da comprare {needed.length > 0 && <span className="count">{needed.length}</span>}</h2>
        {needed.length === 0 ? (
          <p className="muted">Non manca niente.</p>
        ) : (
          <ul className="items">
            {needed.map((item) => (
              <NeededRow key={item.id} item={item} now={now} />
            ))}
          </ul>
        )}
      </section>

      {bought.length > 0 && (
        <section>
          <h2>Comprati di recente</h2>
          <ul className="items">
            {bought.map((item) => (
              <BoughtRow key={item.id} item={item} now={now} />
            ))}
          </ul>
        </section>
      )}
    </>
  );
}

function NeededRow({ item, now }: { item: Item; now: Date }) {
  const other = item.status === "out" ? "low" : "out";
  return (
    <li className={`item ${item.status}`}>
      <div className="item-main">
        <span className="item-name">{item.name}</span>
        <span className={`badge ${item.status}`}>{STATUS_LABEL[item.status]}</span>
        <span className="meta">
          Aggiunto da {firstName(item.addedByName)} · {timeAgo(item.createdAt, now)}
        </span>
      </div>
      <div className="item-actions">
        <form action={setStatusAction}>
          <input type="hidden" name="id" value={item.id} />
          <button type="submit" name="status" value="bought" className="btn bought">Comprato</button>
        </form>
        <form action={setStatusAction}>
          <input type="hidden" name="id" value={item.id} />
          <button type="submit" name="status" value={other} className="btn small">
            {other === "out" ? "È finito" : "Sta finendo"}
          </button>
        </form>
        <form action={deleteItemAction}>
          <input type="hidden" name="id" value={item.id} />
          <button type="submit" className="link danger" aria-label={`Elimina ${item.name}`}>Elimina</button>
        </form>
      </div>
    </li>
  );
}

function BoughtRow({ item, now }: { item: Item; now: Date }) {
  return (
    <li className="item bought">
      <div className="item-main">
        <span className="item-name">{item.name}</span>
        <span className="meta">
          Comprato da {firstName(item.statusChangedByName)} · {timeAgo(item.statusChangedAt, now)}
        </span>
      </div>
      <div className="item-actions">
        <form action={setStatusAction}>
          <input type="hidden" name="id" value={item.id} />
          <button type="submit" name="status" value="low" className="btn small">Sta finendo</button>
          <button type="submit" name="status" value="out" className="btn small">Finito</button>
        </form>
      </div>
    </li>
  );
}
