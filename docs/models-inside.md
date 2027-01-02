# A model on another model

Three models can show a second one: **Video** on a plane, **Video Solids** on the faces
of a cube or another solid, and **Rutt-Etra** as a relief of lines. This page says how to
set that up, and which control turns what.

- [Start here](#start-here)
- [Which of the two a knob turns](#which-of-the-two-a-knob-turns)
- [How the globe lies on the cube](#how-the-globe-lies-on-the-cube)
- [The camera at the cube](#the-camera-at-the-cube)
- [Several streams and models at once](#several-streams-and-models-at-once)
- [Other solids, and none](#other-solids-and-none)
- [Every control that moves a camera or a model](#every-control-that-moves-a-camera-or-a-model)
- [Video in the lines of the model](#video-in-the-lines-of-the-model)

## Start here

1. Turn MODEL (1.3.1) to Video Solids, which is in Video and opens as a cube.
2. Turn SOURCE to MODEL. A second MODEL knob, named INSIDE, appears beside it.
3. Pick the model that goes on the faces with INSIDE, for example Globe.

Or open [the globe in the cube](https://chaosrack.magnetosphere.net/#videocube&ivm=globe&ar=0&p.faces=2&rot=335,35,0).
SOURCE can also be a station, a file, the camera or a test pattern. Then that is what the
faces show, and there is no model inside.

## Which of the two a knob turns

LAYER stands in bay 1, in the place after INSIDE. It is there only with SOURCE on MODEL.

- **1 outer** has the View module, the mouse and bay 1's knobs on the cube.
- **2 inner** has all of them on the model inside.

LAYER changes nothing in the picture. The right mouse button on the model, or a finger
held on it, offers the same choice.

## How the globe lies on the cube

FACES is the cube's knob at 1.3.3, with LAYER on outer.

![same, cams, wind, and held with the cube turned](img/inside/faces.jpg)

*same, cams, wind, and held after the cube was turned*

| FACES | What you see | Open it |
|---|---|---|
| same | One picture, the same on every face | [same](https://chaosrack.magnetosphere.net/#videocube&ivm=globe&ar=0&p.faces=0&rot=335,35,0) |
| cams | A globe in the middle of each face, seen from that side. Six cameras stand around it. | [cams](https://chaosrack.magnetosphere.net/#videocube&ivm=globe&ar=0&p.faces=1&rot=335,35,0) |
| wind | One globe that seems to float inside the cube. The faces are windows, and are drawn again for wherever you look from. | [wind](https://chaosrack.magnetosphere.net/#videocube&ivm=globe&ar=0&p.faces=2&rot=335,35,0) |
| chan | A different picture on each face, from the inputs | [chan](https://chaosrack.magnetosphere.net/#videocube&ar=0&p.faces=3&rot=335,35,0) |
| held | The picture of wind, right from where a camera stands and not from where you do | [held](https://chaosrack.magnetosphere.net/#videocube&ivm=globe&ar=0&p.faces=4&vce=-25,35,0&rot=335,35,0) |
| mods | A chaotic attractor or another line figure of its own on each, and live stations between them | [mods](https://chaosrack.magnetosphere.net/#videocube&ar=0&p.faces=5&rot=335,35,0) |

### Breaking the illusion

1. With FACES on wind, turn the cube to where you want the picture to be right.
2. Turn FACES to held. Nothing changes yet.
3. Turn the cube, with LAYER on outer. The globe stretches and tears at the edges,
   because it is paint on the faces. Turn back and it is whole again.

A link keeps the place: [the cube turned away from it](https://chaosrack.magnetosphere.net/#videocube&ivm=globe&ar=0&p.faces=4&vce=-25,35,0&rot=335,80,0).

### Does the globe turn with the cube?

FRAME says so. It is at 1.3.2 with LAYER on inner.

- **rack**: the globe stands still while the cube turns around it.
- **picture**: the globe is fixed to the cube and turns along with it. It still looks
  as if it is inside.

## The camera at the cube

With FACES on held a camera films the globe, and its picture is thrown on the faces from
the spot where it stands. The **Camera** module in the last bay (19.3) moves it. It does
nothing with any other FACES.

![The picture as FACES comes to held, from the room after the camera has moved, and as the camera sees that](img/inside/camera.jpg)

*The cube as FACES comes to held, then from the room after the camera has moved on, and the
same as the camera sees it*

- **X, Y, Z** move the camera around the cube. It starts where your own eye is as FACES
  comes to held. The small knob in the middle of each is a speed: give Y a little and the
  camera goes round by itself. Whenever it passes your eye, the globe falls into place.
- **SCREEN** on *camera* puts what the camera sees on the scene. There the globe is always
  right and the cube goes round it, and a drag on the scene moves the camera. On *room* you
  are back at your own eye, and a drag turns the cube.
- The TV's monitor has the picture the camera takes, by itself.
- The View module still turns the cube, and its speeds keep it turning, so the cube and the
  camera can go their own ways.
- With FRAME on rack the camera films the same side of the globe wherever it goes. On
  picture it goes around the globe and films its other sides too.

Try [the camera on its way](https://chaosrack.magnetosphere.net/#videocube&ivm=globe&ar=0&p.faces=4&vce=-25,35,0&vcry=0.15&rot=335,35,0),
and [the same as it sees it](https://chaosrack.magnetosphere.net/#videocube&ivm=globe&ar=0&p.faces=4&vce=-25,35,0&vcry=0.15&vcv=camera&rot=335,35,0).

## Several streams and models at once

The rack has twenty inputs. Each has a SOURCE of its own: a station, a file, the camera,
a test pattern or a model. They all play on while you work on one of them.

**INPUT** is at 2.1.3, under the Monitor of bay 2.

![Three inputs, one after the other, on the Monitor](img/inside/inputs.jpg)

*INPUT on 1, 2 and 3: a model, a test pattern and another model*

- **scene** has the knobs on the model on the screen, as always.
- **1 to 20** has them on one input, whatever is on the scene. The Monitor shows that
  input alone, bay 1 has its SOURCE, KIND and TUNE and the knobs of the model on it, and the
  View turns that model. A drag on the Monitor turns it too. The scene stays as it is.

To open two stations and look at each:

1. Turn INPUT to 1. Turn SOURCE to TV, and pick a station with KIND and TUNE.
2. Turn INPUT to 2, and do the same with another one.
3. Turn INPUT back and forth. The Monitor shows the one you are at, and you hear it.

Then put them together:

| To have | Do this |
|---|---|
| One on each face of a solid | Video Solids, FACES on chan |
| Them side by side, with no solid | Video Solids, SOLID on row, grid or ring |
| One inside the lines of a model | SRC on VIDEO, see [below](#video-in-the-lines-of-the-model) |
| One going over into another | The Reveal module (19.1), with FROM and TO |
| One by itself on the whole screen | The model Video |

CHAN on the Video Solids is the same choice as INPUT, for when you are at their knobs.

A link carries the models and the test patterns on the inputs, and no stations or files.

## Other solids, and none

SOLID (1.6.2) makes the cube a tetrahedron, an octahedron, a dodecahedron, an icosahedron
or a hexagonal prism. Everything above works on each of them.

![A dodecahedron with a picture on each face, and six inputs in a ring](img/inside/solids.jpg)

- **row**, **grid** and **ring** have no solid: COUNT inputs stand free beside one another,
  always turned to you, and what is black in them is clear. Press one and the knobs are on it.
  Try [six in a ring](https://chaosrack.magnetosphere.net/#videocube&ar=0&p.solid=8&p.count=6&rot=345,10,0&vc=1.globe,TEST1,lorenz,torus,TEST3,rossler).
- **ENDLESS** has each face take the next input while it is out of sight.
- **SHATTER** breaks the faces into flying pieces, and puts them together as the next input.

## All of them at once: the ball

With SOLID on sphere the solid is a ball of flat faces, and SIZE is how many it has, from 12 to 512.
With FACES on mods each face has a model of its own. There are 371 of them, the chaotic attractors first.

- [A ball with 271 attractors](https://chaosrack.magnetosphere.net/#videocube&ar=0&rot=20,0,0&p.faces=5&p.solid=9&p.size=271)
- [A ball with 92 faces, half of them live TV](https://chaosrack.magnetosphere.net/#videocube&ar=0&rot=20,0,0&p.faces=5&p.solid=9&p.size=92&p.tv=46)

TV is how many of the faces have a live station. Which stations those are is for COUNTRY, KIND, FIND and ALL of the Video bay to say.
A face shows its model until its station has a picture, which can take half a minute. The 48 nearest to you play, and the others keep the last picture they had until you turn them to you.

Click a face to have what is on it at the Video bay's knobs: a station comes on there with its sound, and a model with its own knobs. A drag turns the ball.

The desktop window has the models on the faces, and not yet the stations.

## Every control that moves a camera or a model

| To do this | Use |
|---|---|
| Turn the outer model | A drag, or X, Y and Z in the View module (bay 2), LAYER on outer |
| Turn the model inside | The same, LAYER on inner. A drag on the TV's screen turns it too. |
| Turn a model that is on an input only | The View module or a drag on the Monitor, INPUT on its number |
| Zoom either one | The wheel, a pinch, or ZOOM in the View module |
| Move either one sideways | A drag with Shift or two fingers, or POS |
| Keep either one spinning | The small knob in the middle of X, Y or Z |
| Set one square to you | ↺ on X, Y and Z of the model inside. At 0, 0, 0 it is square. |
| Choose what the cameras of cams see | They stand square to the faces. Turn the model inside. |
| Move the camera of held | X, Y and Z of the Camera module (19.3) |
| Look through that camera | SCREEN of the Camera module. A drag then moves it. |

There is no lens knob, and your own eye stays where it is: the View module turns the model
in front of it. The cameras of cams can not be moved one by one.

## Video in the lines of the model

The lines of the model inside can show a station, as if they were holes in a wall.

1. Turn INPUT to 1, SOURCE to MODEL and INSIDE to Globe.
2. Turn INPUT to 2, SOURCE to TV, and pick a station with KIND and TUNE. Turn INPUT back to 1.
3. Turn SRC, in the Colors module, to VIDEO.

- **VIDEO** keeps the picture still behind the lines. **WRAP** lays it around the model.
- TRAIL's + keeps the lines, so that a turning globe opens a porthole on the video.
- PERIOD is the size of the picture and SHIFT moves it sideways.
- N on SRC gives the half that is turned away the opposite colors.

The station on the other input is heard.
