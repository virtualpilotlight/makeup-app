import React, { useEffect, useState } from "react";
import { createRoot } from "react-dom/client";
import { Button, Card, Container, Header, Icon, Message, Segment } from "semantic-ui-react";
import "semantic-ui-css/semantic.min.css";

const endpoint = "http://localhost:8080";

function CardItems() {
  const [items, setItems] = useState([]);
  const [error, setError] = useState("");

  useEffect(() => {
    fetch(`${endpoint}/events`)
      .then((res) => {
        if (!res.ok) throw new Error(`server said ${res.status}`);
        return res.json();
      })
      .then(setItems)
      .catch((err) => setError(err.message));
  }, []);

  if (error) return <Message negative>Could not load items: {error}</Message>;

  return (
    <Card.Group itemsPerRow={1}>
      {items.map((item) => (
        <Card color="purple" key={item.ID}>
          <Card.Content>
            <Card.Header>{item.Title}</Card.Header>
            <Card.Description>{item.Description}</Card.Description>
          </Card.Content>
          <Card.Content extra>
            {/* these buttons don't do anything yet */}
            <div className="ui three buttons">
              <Button inverted color="blue"><Icon name="star" />have it</Button>
              <Button inverted color="pink"><Icon name="heart" />want it</Button>
              <Button inverted color="violet"><Icon name="info circle" />more info</Button>
            </div>
          </Card.Content>
        </Card>
      ))}
    </Card.Group>
  );
}

createRoot(document.getElementById("app")).render(
  <Container>
    <Segment inverted>
      <Header as="h1" color="violet">MakeupDB</Header>
      <p>this is an app to store your makeup</p>
    </Segment>
    <CardItems />
  </Container>
);
