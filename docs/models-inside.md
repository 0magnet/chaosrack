# A model on another model

Three models can show a second one: **Video** on a plane, **Video Cube** on the faces
of a cube, and **Rutt-Etra** as a relief of lines. This page says how to set that up, and
which control turns what.

## Start here

1. Turn MODEL (1.3.1) to Video Cube.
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

| FACES | What you see | Open it |
|---|---|---|
| same | One picture, the same on every face | [same](https://chaosrack.magnetosphere.net/#videocube&ivm=globe&ar=0&p.faces=0&rot=335,35,0) |
| cams | A globe in the middle of each face, seen from that side. Six cameras stand around it. | [cams](https://chaosrack.magnetosphere.net/#videocube&ivm=globe&ar=0&p.faces=1&rot=335,35,0) |
| wind | One globe that seems to float inside the cube. The faces are windows, and are drawn again for wherever you look from. | [wind](https://chaosrack.magnetosphere.net/#videocube&ivm=globe&ar=0&p.faces=2&rot=335,35,0) |
| chan | A different picture on each face, from the channels of the Video bay | [chan](https://chaosrack.magnetosphere.net/#videocube&ar=0&p.faces=3&rot=335,35,0) |
| held | The picture of wind, kept as it was. It is right from one place only. | [held](https://chaosrack.magnetosphere.net/#videocube&ivm=globe&ar=0&p.faces=4&vce=-25,35,0&rot=335,35,0) |

### Breaking the illusion

1. With FACES on wind, turn the cube to where you want the picture to be right.
2. Turn FACES to held. Nothing changes yet.
3. Turn the cube, with LAYER on outer. The globe stretches and tears at the edges,
   because it is paint on the faces. Turn back and it is whole again.

To hold it from another side, go to wind, turn the cube, and come back to held. A link
keeps the place: [the cube turned away from it](https://chaosrack.magnetosphere.net/#videocube&ivm=globe&ar=0&p.faces=4&vce=-25,35,0&rot=335,80,0).

### Does the globe turn with the cube?

FRAME says so. It is at 1.3.2 with LAYER on inner.

- **rack**: the globe stands still while the cube turns around it.
- **picture**: the globe is fixed to the cube and turns along with it. It still looks
  as if it is inside.

## Every control that moves a camera or a model

| To do this | Use |
|---|---|
| Turn the outer model | A drag, or X, Y and Z in the View module (bay 2), LAYER on outer |
| Turn the model inside | The same, LAYER on inner. A drag on the TV's screen turns it too. |
| Zoom either one | The wheel, a pinch, or ZOOM in the View module |
| Move either one sideways | A drag with Shift or two fingers, or POS |
| Keep either one spinning | The small knob in the middle of X, Y or Z |
| Set one square to you | ↺ on X, Y and Z of the model inside. At 0, 0, 0 it is square. |
| Choose what the six cameras see | FACES on cams. They always stand square to the faces. |
| Choose where the held picture is right from | The pose as FACES turns to held |

There is no camera that flies through the scene, and no lens knob: the scene has
one eye, and the View module turns the model in front of it. The six cameras of cams can
not be moved one by one.

## Video in the lines of the model

The lines of the model inside can show a station, as if they were holes in a wall.

1. Put the globe inside, on channel 1.
2. Turn CHAN to 2, SOURCE to TV, and pick a station with KIND and TUNE. Turn CHAN back to 1.
3. Turn SRC, in the Colors module, to VIDEO.

- **VIDEO** keeps the picture still behind the lines. **WRAP** lays it around the model.
- TRAIL's + keeps the lines, so that a turning globe opens a porthole on the video.
- PERIOD is the size of the picture and SHIFT moves it sideways.
- N on SRC gives the half that is turned away the opposite colors.

The station on the other channel is heard.
